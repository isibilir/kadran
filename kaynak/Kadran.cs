using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.IO.MemoryMappedFiles;
using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;
using System.Windows.Forms;

public static class KadranSunucu
{
    static string _file, _src;
    static readonly object _lock = new object();
    static byte[] _data; static bool _gzip; static DateTime _at = DateTime.MinValue;

    static TcpListener _listener; public static int Port;

    // Port doluysa SocketException verir
    public static void Listen(int port)
    {
        _listener = new TcpListener(IPAddress.Any, port);
        _listener.ExclusiveAddressUse = true;
        _listener.Start(); Port = port;
    }

    public static void Start(string file, string src, string ayar)
    {
        _file = file; _src = src; _ayar = ayar; _av = AyarSurum();
        Thread t = new Thread(Accept); t.IsBackground = true; t.Start();
    }

    // ---- Panelin ortak ayarlari (gorunum, sensor secimleri, kart sirasi): araclar/ayarlar.json ----
    // Agdan yazilabilen tek sey budur. Icerigi panel denetler, sunucu yalnizca saklar.
    static string _ayar; static long _av; const int AyarSinir = 4000000;
    static readonly object _ayarLock = new object();

    static long AyarSurum()
    {
        try { return File.Exists(_ayar) ? (long)(File.GetLastWriteTimeUtc(_ayar) - new DateTime(1970, 1, 1)).TotalMilliseconds : 0; } catch (Exception) { return 0; }
    }

    static void AyarYaz(byte[] d)
    {
        lock (_ayarLock)
        {
            string g = _ayar + ".yeni";
            File.WriteAllBytes(g, d);
            if (File.Exists(_ayar)) File.Delete(_ayar);
            File.Move(g, _ayar);
            _av = Math.Max(AyarSurum(), _av + 1);
        }
    }

    // Yalnizca panelin kendi sayfasindan gelen kayit kabul edilir
    static void AyarKaydet(Stream s, string host, string origin, string tur, string boy, byte[] bas)
    {
        int n;
        if (!Same(origin, "http://" + host) || !tur.StartsWith("application/json", StringComparison.OrdinalIgnoreCase)) { Send(s, "403 Forbidden", "text/plain", new byte[0], false); return; }
        if (!int.TryParse(boy, NumberStyles.None, CultureInfo.InvariantCulture, out n) || n < 2 || n > AyarSinir) { Send(s, "413 Payload Too Large", "text/plain", new byte[0], false); return; }
        byte[] d = new byte[n]; int k = Math.Min(n, bas.Length); Array.Copy(bas, d, k);
        while (k < n) { int r = s.Read(d, k, n - k); if (r <= 0) return; k += r; }
        if (d[0] != '{' || d[n - 1] != '}') { Send(s, "400 Bad Request", "text/plain", new byte[0], false); return; }
        try { AyarYaz(d); } catch (Exception) { Send(s, "500 Internal Server Error", "text/plain", new byte[0], false); return; }
        Send(s, "200 OK", "application/json", Encoding.ASCII.GetBytes("{\"av\":" + _av + "}"), false);
    }

    public static string FpsState() { lock (_pmLock) return _pmState; }

    static void Accept()
    {
        while (true)
        {
            TcpClient c = _listener.AcceptTcpClient();
            ThreadPool.QueueUserWorkItem(delegate { Handle(c); });
        }
    }

    // ---- Yardimci programlarin Kadran ile birlikte kapanmasi ----
    // Is nesnesi (job): Kadran nasil kapanirsa kapansin Windows icindeki islemleri de kapatir.
    [StructLayout(LayoutKind.Sequential)] struct Basic { public long A, B; public uint Flags; public UIntPtr Min, Max; public uint Active; public UIntPtr Aff; public uint Pri, Sch; }
    [StructLayout(LayoutKind.Sequential)] struct Ext { public Basic Basic; public ulong R, W, O, Rb, Wb, Ob; public UIntPtr Pm, Jm, Pp, Pj; }
    [DllImport("kernel32.dll", CharSet = CharSet.Unicode)] static extern IntPtr CreateJobObject(IntPtr sec, string name);
    [DllImport("kernel32.dll")] static extern bool SetInformationJobObject(IntPtr job, int cls, ref Ext info, int len);
    [DllImport("kernel32.dll")] static extern bool AssignProcessToJobObject(IntPtr job, IntPtr process);
    static IntPtr _job;

    public static bool AddToJob(Process p)
    {
        try
        {
            if (_job == IntPtr.Zero)
            {
                _job = CreateJobObject(IntPtr.Zero, null);
                Ext e = new Ext(); e.Basic.Flags = 0x2000; // KILL_ON_JOB_CLOSE
                if (!SetInformationJobObject(_job, 9, ref e, Marshal.SizeOf(typeof(Ext)))) return false;
            }
            return AssignProcessToJobObject(_job, p.Handle);
        }
        catch (Exception) { return false; }
    }

    // Pencere kapatilinca LibreHardwareMonitor'a once duzgun kapanmasi soylenir
    delegate bool EnumProc(IntPtr w, IntPtr l);
    [DllImport("user32.dll")] static extern bool EnumWindows(EnumProc f, IntPtr l);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] static extern int GetWindowText(IntPtr w, StringBuilder s, int n);
    [DllImport("user32.dll")] static extern bool PostMessage(IntPtr w, uint msg, IntPtr a, IntPtr b);
    static Process _lhm;

    public static void CloseWithMe(Process lhm)
    {
        _lhm = lhm; AddToJob(lhm);
    }

    public static void Shutdown()
    {
        try
        {
            if (_lhm == null || _lhm.HasExited) return;
            uint id = (uint)_lhm.Id;
            EnumWindows(delegate(IntPtr w, IntPtr l)
            {
                uint pid; GetWindowThreadProcessId(w, out pid);
                if (pid != id) return true;
                StringBuilder s = new StringBuilder(64); GetWindowText(w, s, 64);
                if (s.ToString().StartsWith("Libre Hardware Monitor")) PostMessage(w, 0x10, IntPtr.Zero, IntPtr.Zero);
                return true;
            }, IntPtr.Zero);
            _lhm.WaitForExit(3000);
        }
        catch (Exception) { }
    }

    // Yalnizca ev agi ve bu bilgisayar
    static bool IsLocal(IPAddress a)
    {
        byte[] b = a.GetAddressBytes();
        return b.Length == 4 && (b[0] == 127 || b[0] == 10 || (b[0] == 192 && b[1] == 168) ||
               (b[0] == 172 && b[1] >= 16 && b[1] <= 31) || (b[0] == 169 && b[1] == 254));
    }

    // Baska bir sitenin alan adiyla gelen istekleri reddet (DNS rebinding)
    static bool HostOk(string host)
    {
        int i = host.LastIndexOf(':');
        if (i >= 0) host = host.Substring(0, i);
        IPAddress ip;
        string me = Environment.MachineName;
        return IPAddress.TryParse(host, out ip) || Same(host, "localhost") || Same(host, me) || Same(host, me + ".local");
    }

    static bool Same(string a, string b) { return string.Equals(a, b, StringComparison.OrdinalIgnoreCase); }

    static void Handle(TcpClient c)
    {
        try
        {
            using (c)
            {
                if (!IsLocal(((IPEndPoint)c.Client.RemoteEndPoint).Address)) return;
                c.ReceiveTimeout = 10000; c.SendTimeout = 10000;
                NetworkStream s = c.GetStream();
                byte[] bas; string head = ReadHead(s, out bas);
                if (head == null) return;
                string[] lines = head.Split(new string[] { "\r\n" }, StringSplitOptions.None);
                string[] req = lines[0].Split(' ');
                string host = Baslik(lines, "Host:");
                bool kayit = req.Length > 1 && req[0] == "POST" && req[1] == "/ayar.json";
                if (!kayit && (req.Length < 2 || req[0] != "GET")) { Send(s, "405 Method Not Allowed", "text/plain", new byte[0], false); return; }
                if (!HostOk(host)) { Send(s, "403 Forbidden", "text/plain", new byte[0], false); return; }
                if (kayit) { AyarKaydet(s, host, Baslik(lines, "Origin:"), Baslik(lines, "Content-Type:"), Baslik(lines, "Content-Length:"), bas); return; }
                string path = req[1].Split('?')[0];
                if (path == "/" || path == "/panel.html")
                    Send(s, "200 OK", "text/html; charset=utf-8", File.ReadAllBytes(_file), false);
                else if (path == "/data.json")
                {
                    byte[] d; bool z;
                    if (Fetch(out d, out z)) Send(s, "200 OK", "application/json; charset=utf-8", d, z);
                    else Send(s, "502 Bad Gateway", "text/plain", new byte[0], false);
                }
                else if (path == "/fps.json")
                    Send(s, "200 OK", "application/json; charset=utf-8", Encoding.UTF8.GetBytes(FpsAndAct()), false);
                else if (path == "/ayar.json")
                {
                    byte[] d; lock (_ayarLock) d = File.Exists(_ayar) ? File.ReadAllBytes(_ayar) : Encoding.ASCII.GetBytes("{}");
                    Send(s, "200 OK", "application/json; charset=utf-8", d, false);
                }
                else Send(s, "404 Not Found", "text/plain", new byte[0], false);
            }
        }
        catch (Exception) { } // tablet baglantiyi kapatmis olabilir
    }

    static string Baslik(string[] lines, string ad)
    {
        foreach (string h in lines) if (h.StartsWith(ad, StringComparison.OrdinalIgnoreCase)) return h.Substring(ad.Length).Trim();
        return "";
    }

    // kalan: basliktan sonra okunmus olan govde baslangici
    static string ReadHead(Stream s, out byte[] kalan)
    {
        kalan = new byte[0];
        byte[] buf = new byte[16384]; int n = 0;
        while (n < buf.Length)
        {
            int r = s.Read(buf, n, buf.Length - n);
            if (r <= 0) return null;
            n += r;
            string t = Encoding.ASCII.GetString(buf, 0, n);
            int e = t.IndexOf("\r\n\r\n", StringComparison.Ordinal);
            if (e >= 0) { kalan = new byte[n - e - 4]; Array.Copy(buf, e + 4, kalan, 0, kalan.Length); return t.Substring(0, e); }
        }
        return null;
    }

    [DllImport("user32.dll")] static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr w, out uint pid);

    // RTSS aciksa ondan, degilse PresentMon'dan
    static string AnyFps()
    {
        string a = Fps();
        if (a.StartsWith("{\"state\":\"ok\"")) return a;
        string m = PmFps(Fullscreen());
        if (m.StartsWith("{\"state\":\"ok\"")) return m;
        return a.TrimEnd('}') + ",\"pm\":" + m + "}";
    }

    // ---- PresentMon (Intel): kareleri Windows'un olay kaydindan okur, oyuna baglanmaz ----
    class Frame { public DateTime At; public double Ms; }
    class App { public string Name; public Queue<Frame> Q = new Queue<Frame>(); }
    static readonly object _pmLock = new object();
    static readonly Dictionary<uint, App> _apps = new Dictionary<uint, App>();
    static string _pmState = "dosya-yok"; static string _pmErr = ""; static uint _game;
    static int _cApp = -1, _cPid = -1, _cMs = -1;

    public static void StartPresentMon(string exe)
    {
        try
        {
            ProcessStartInfo i = new ProcessStartInfo(exe, "--output_stdout --no_console_stats --stop_existing_session --session_name Kadran " +
                "--no_track_gpu --no_track_input --no_track_display --exclude dwm.exe --exclude explorer.exe");
            i.UseShellExecute = false; i.CreateNoWindow = true; i.RedirectStandardOutput = true; i.RedirectStandardError = true;
            Process p = new Process(); p.StartInfo = i; p.EnableRaisingEvents = true;
            p.OutputDataReceived += delegate(object s, DataReceivedEventArgs e) { if (e.Data != null) PmLine(e.Data); };
            p.ErrorDataReceived += delegate(object s, DataReceivedEventArgs e)
            {
                if (e.Data == null || e.Data.IndexOf("error", StringComparison.OrdinalIgnoreCase) < 0) return;
                lock (_pmLock) { _pmErr = e.Data.Trim(); if (e.Data.Contains("access denied")) _pmState = "izin"; }
            };
            p.Exited += delegate { lock (_pmLock) { if (_pmState != "izin") _pmState = "kapandi"; } };
            _pmState = "bekliyor";
            p.Start(); AddToJob(p); p.BeginOutputReadLine(); p.BeginErrorReadLine();
        }
        catch (Exception e) { _pmState = "kapandi"; _pmErr = e.Message; }
    }

    static void PmLine(string line)
    {
        string[] c = line.Split(',');
        lock (_pmLock)
        {
            if (_cMs < 0)
            {
                _cApp = Array.IndexOf(c, "Application"); _cPid = Array.IndexOf(c, "ProcessID"); _cMs = Array.IndexOf(c, "MsBetweenPresents");
                return;
            }
            uint pid; double ms;
            if (c.Length <= _cMs || !uint.TryParse(c[_cPid], out pid) ||
                !double.TryParse(c[_cMs], NumberStyles.Float, CultureInfo.InvariantCulture, out ms) || ms <= 0) return;
            App a;
            if (!_apps.TryGetValue(pid, out a)) { a = new App(); a.Name = c[_cApp]; _apps[pid] = a; }
            a.Q.Enqueue(new Frame { At = DateTime.UtcNow, Ms = ms });
            while (a.Q.Count > 2000) a.Q.Dequeue();
        }
    }

    // full: o an tam ekran olan pencerenin islemi. Oyundan cikilip kare uretimi surdukce son oyun gosterilir.
    public static string PmFps(uint full)
    {
        lock (_pmLock)
        {
            if (_pmState != "bekliyor")
            {
                string why = _pmErr.Replace((char)92, '/').Replace('"', ' ');
                return "{\"state\":\"" + _pmState + "\",\"why\":\"" + why + "\"}";
            }
            DateTime from = DateTime.UtcNow.AddSeconds(-1.2);
            List<uint> dead = new List<uint>();
            foreach (KeyValuePair<uint, App> k in _apps)
            {
                while (k.Value.Q.Count > 0 && k.Value.Q.Peek().At < from) k.Value.Q.Dequeue();
                if (k.Value.Q.Count == 0) dead.Add(k.Key);
            }
            foreach (uint d in dead) _apps.Remove(d);
            if (full != 0 && _apps.ContainsKey(full) && !NotGame(_apps[full].Name)) _game = full;
            App g;
            if (!_apps.TryGetValue(_game, out g)) return State("bekliyor");
            double sum = 0; foreach (Frame f in g.Q) sum += f.Ms;
            return Ok(g.Name, 1000.0 * g.Q.Count / sum, sum / g.Q.Count);
        }
    }

    // ---- O an ne yapiliyor: oyun, video duzenleme, 3D ----
    // Yalnizca islem adina ve dosya yoluna bakilir (Gorev Yoneticisi gibi), programin icine girilmez.
    // Listede olmayan programlarin adi tablete gonderilmez.
    [DllImport("kernel32.dll")] static extern IntPtr OpenProcess(uint access, bool inherit, uint pid);
    [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
    [DllImport("kernel32.dll", CharSet = CharSet.Unicode)] static extern bool QueryFullProcessImageName(IntPtr h, uint flags, StringBuilder s, ref int n);

    public static string PathOf(uint pid)
    {
        IntPtr h = OpenProcess(0x1000, false, pid); // PROCESS_QUERY_LIMITED_INFORMATION
        if (h == IntPtr.Zero) return null;
        try { StringBuilder s = new StringBuilder(1024); int n = 1024; return QueryFullProcessImageName(h, 0, s, ref n) ? s.ToString() : null; }
        finally { CloseHandle(h); }
    }

    // islem adi (kucuk harf), tur, gorunen ad. Yildizla bitenler baslangica gore eslesir.
    static readonly string[] Tools = {
        "adobe premiere pro|video|Premiere Pro", "resolve|video|DaVinci Resolve", "afterfx|video|After Effects", "vegas*|video|VEGAS Pro",
        "capcut|video|CapCut", "wondershare filmora*|video|Filmora", "filmora*|video|Filmora", "kdenlive|video|Kdenlive", "shotcut|video|Shotcut",
        "openshot-qt|video|OpenShot", "avidmediacomposer|video|Media Composer",
        "adobe media encoder|kodla|Media Encoder", "aerender|kodla|After Effects", "handbrake*|kodla|HandBrake", "ffmpeg|kodla|FFmpeg", "staxrip|kodla|StaxRip",
        "blender|3d|Blender", "3dsmax*|3d|3ds Max", "maya|3d|Maya", "mayabatch|3d|Maya", "cinema 4d|3d|Cinema 4D", "houdini*|3d|Houdini", "zbrush|3d|ZBrush",
        "keyshot*|3d|KeyShot", "unrealeditor|3d|Unreal Editor", "ue4editor|3d|Unreal Editor", "unity|3d|Unity", "sketchup|3d|SketchUp", "rhino|3d|Rhino",
        "sldworks|3d|SOLIDWORKS", "lumion|3d|Lumion", "twinmotion|3d|Twinmotion" };

    public static string[] ToolOf(string process)
    {
        string n = process.ToLowerInvariant();
        foreach (string t in Tools)
        {
            string[] p = t.Split('|');
            if (p[0].EndsWith("*") ? n.StartsWith(p[0].TrimEnd('*')) : n == p[0]) return p;
        }
        return null;
    }

    // Oyun klasorleri: bu yazidan sonraki ilk klasor oyunun klasorudur
    static readonly string[] GameDirs = { "/steamapps/common/", "/epic games/", "/riot games/", "/xboxgames/", "/gog galaxy/games/", "/gog games/",
        "/ubisoft game launcher/games/", "/ea games/", "/rockstar games/" };
    static readonly string[] NotGameDirs = { "launcher", "riot client", "wallpaper_engine", "steamvr", "steamworks shared", "directxredist", "social club", "gamesave", "borderless gaming", "lossless scaling" };
    static readonly Dictionary<string, string> _names = new Dictionary<string, string>();

    public static string GameFromPath(string path)
    {
        string u = path.Replace((char)92, '/'), low = u.ToLowerInvariant();
        foreach (string d in GameDirs)
        {
            int i = low.IndexOf(d, StringComparison.Ordinal);
            if (i < 0) continue;
            int s = i + d.Length, e = u.IndexOf('/', s);
            if (e < 0) return null;
            string dir = u.Substring(s, e - s), dl = dir.ToLowerInvariant();
            if (Array.IndexOf(NotGameDirs, dl) >= 0 || dl.StartsWith("ue_")) return null;
            if (d != "/steamapps/common/") return dir;
            string key = u.Substring(0, e), name;
            if (!_names.TryGetValue(key, out name)) { name = SteamName(u.Substring(0, i) + "/steamapps", dir) ?? dir; _names[key] = name; }
            return name;
        }
        return null;
    }

    // Steam'in kendi kaydindan oyunun gercek adi
    static string SteamName(string lib, string dir)
    {
        try
        {
            foreach (string f in Directory.GetFiles(lib, "appmanifest_*.acf"))
            {
                string name = null, inst = null;
                foreach (string line in File.ReadAllLines(f, Encoding.UTF8))
                {
                    string[] q = line.Split('"');
                    if (q.Length < 5) continue;
                    if (name == null && Same(q[1], "name")) name = q[3];
                    if (inst == null && Same(q[1], "installdir")) inst = q[3];
                }
                if (name != null && inst != null && Same(inst, dir)) return name;
            }
        }
        catch (Exception) { }
        return null;
    }

    class Busy { public double Cpu; public DateTime At; public double Pct; }
    static readonly object _actLock = new object();
    static Dictionary<int, Busy> _busy = new Dictionary<int, Busy>();
    static string _act = "[]"; static DateTime _actAt = DateTime.MinValue;
    static uint _gamePid; static string _gamePath, _gameName;

    static string FpsAndAct()
    {
        string f = AnyFps(), a;
        try { a = Activity(f); } catch (Exception) { a = "[]"; } // ad bulunamazsa panel calismaya devam eder
        return f.Substring(0, f.Length - 1) + ",\"act\":" + a + ",\"av\":" + _av + Cuda.Json() + "}";
    }

    // [{"k":tur,"n":ad,"f":onde mi,"c":islemci yuzdesi}]  2 saniyede bir yenilenir
    static string Activity(string fps)
    {
        lock (_actLock)
        {
            DateTime now = DateTime.UtcNow;
            if ((now - _actAt).TotalSeconds < 2) return _act;
            _actAt = now; _act = "[]";
            uint front; GetWindowThreadProcessId(GetForegroundWindow(), out front);
            FindGame(front, fps);
            List<string> o = new List<string>();
            if (_gameName != null) o.Add(Item("oyun", _gameName, _gamePid == front, 0));
            foreach (string s in ToolItems(front, now)) o.Add(s);
            _act = "[" + string.Join(",", o.ToArray()) + "]";
            return _act;
        }
    }

    static void FindGame(uint front, string fps)
    {
        if (_gamePid != 0 && PathOf(_gamePid) != _gamePath) { _gamePid = 0; _gameName = null; } // oyun kapandi
        if (front == 0 || front == _gamePid) return;
        string p = PathOf(front);
        if (p == null) return;
        string exe = p.Substring(p.LastIndexOf((char)92) + 1), name = null;
        if (NotGame(exe)) return;
        name = GameFromPath(p);
        // bilinen bir oyun klasorunde degilse: tam ekran ve FPS uretiyorsa oyun sayilir
        if (name == null && Fullscreen() == front && fps.IndexOf("\"app\":\"" + exe + "\"", StringComparison.OrdinalIgnoreCase) >= 0)
        {
            try { FileVersionInfo v = FileVersionInfo.GetVersionInfo(p); name = string.IsNullOrEmpty(v.ProductName) ? v.FileDescription : v.ProductName; } catch (Exception) { }
            if (string.IsNullOrEmpty(name) || name.Trim().Length < 2) name = exe.Substring(0, Math.Max(1, exe.Length - 4));
        }
        if (name != null) { _gamePid = front; _gamePath = p; _gameName = name.Trim(); }
    }

    public static List<string> ToolItems(uint front, DateTime now)
    {
        Dictionary<string, double> pct = new Dictionary<string, double>(); // "tur|ad" -> toplam islemci
        Dictionary<string, bool> fg = new Dictionary<string, bool>();
        Dictionary<int, Busy> keep = new Dictionary<int, Busy>();
        foreach (Process p in Process.GetProcesses())
        {
            using (p)
            {
                string[] t = ToolOf(p.ProcessName);
                if (t == null) continue;
                Busy b = new Busy(); b.At = now; Busy old;
                try { b.Cpu = p.TotalProcessorTime.TotalSeconds; } catch (Exception) { }
                if (_busy.TryGetValue(p.Id, out old) && now > old.At)
                    b.Pct = Math.Max(0, Math.Min(100, 100 * (b.Cpu - old.Cpu) / ((now - old.At).TotalSeconds * Environment.ProcessorCount)));
                keep[p.Id] = b;
                string key = t[1] + "|" + t[2]; double sum; pct.TryGetValue(key, out sum);
                pct[key] = sum + b.Pct;
                if ((uint)p.Id == front) fg[key] = true;
            }
        }
        _busy = keep;
        List<string> o = new List<string>();
        foreach (KeyValuePair<string, double> k in pct)
        {
            string[] t = k.Key.Split('|');
            o.Add(Item(t[0], t[1], fg.ContainsKey(k.Key), k.Value));
        }
        return o;
    }

    static string Item(string kind, string name, bool front, double cpu)
    {
        StringBuilder b = new StringBuilder();
        foreach (char c in name) if (c >= ' ' && c != '"' && c != (char)92) b.Append(c);
        return "{\"k\":\"" + kind + "\",\"n\":\"" + b + "\",\"f\":" + (front ? "true" : "false") + ",\"c\":" + cpu.ToString("F0", CultureInfo.InvariantCulture) + "}";
    }

    static bool NotGame(string n)
    {
        n = n.ToLowerInvariant().Replace(".exe", "");
        if (ToolOf(n) != null) return true;
        return Array.IndexOf(new string[] { "chrome", "msedge", "firefox", "brave", "opera", "zen", "vlc", "claude", "discord", "code",
            "steamwebhelper", "searchhost", "shellexperiencehost", "applicationframehost", "nvidia overlay", "photos", "powerpnt" }, n) >= 0;
    }

    [StructLayout(LayoutKind.Sequential)] struct Rect { public int L, T, R, B; }
    [StructLayout(LayoutKind.Sequential)] struct MonInfo { public int Size; public Rect Mon, Work; public uint Flags; }
    [DllImport("user32.dll")] static extern bool GetWindowRect(IntPtr w, out Rect r);
    [DllImport("user32.dll")] static extern IntPtr MonitorFromWindow(IntPtr w, uint f);
    [DllImport("user32.dll")] static extern bool GetMonitorInfo(IntPtr m, ref MonInfo i);

    // Ondeki pencere ekranin tamamini kapliyorsa islem numarasi, yoksa 0
    static uint Fullscreen()
    {
        try
        {
            IntPtr w = GetForegroundWindow(); uint pid; Rect r;
            MonInfo m = new MonInfo(); m.Size = Marshal.SizeOf(typeof(MonInfo));
            if (w == IntPtr.Zero || !GetWindowRect(w, out r) || !GetMonitorInfo(MonitorFromWindow(w, 2), ref m)) return 0;
            if (r.L > m.Mon.L + 2 || r.T > m.Mon.T + 2 || r.R < m.Mon.R - 2 || r.B < m.Mon.B - 2) return 0;
            GetWindowThreadProcessId(w, out pid);
            return pid;
        }
        catch (Exception) { return 0; }
    }

    static string Ok(string app, double fps, double ms)
    {
        StringBuilder b = new StringBuilder();
        foreach (char c in app) if (c >= ' ' && c != '"' && c != (char)92) b.Append(c);
        return "{\"state\":\"ok\",\"app\":\"" + b + "\",\"fps\":" + fps.ToString("F1", CultureInfo.InvariantCulture) +
            ",\"ms\":" + ms.ToString("F2", CultureInfo.InvariantCulture) + "}";
    }

    // RTSS'in paylasimli belleginden FPS (yalnizca okuma)
    static string Fps()
    {
        try
        {
            using (MemoryMappedFile f = MemoryMappedFile.OpenExisting("RTSSSharedMemoryV2", MemoryMappedFileRights.Read))
            using (MemoryMappedViewAccessor v = f.CreateViewAccessor(0, 0, MemoryMappedFileAccess.Read))
            {
                uint pid = 0;
                GetWindowThreadProcessId(GetForegroundWindow(), out pid);
                return ParseRtss(v, unchecked((uint)Environment.TickCount), pid);
            }
        }
        catch (FileNotFoundException) { return State("kapali"); }
        catch (UnauthorizedAccessException) { return State("erisim"); }
        catch (Exception) { return State("hata"); }
    }

    static string State(string s) { return "{\"state\":\"" + s + "\"}"; }

    // Ondeki pencere FPS uretiyorsa o, yoksa en yuksek FPS'li uygulama
    public static string ParseRtss(UnmanagedMemoryAccessor v, uint now, uint foreground)
    {
        if (v.ReadUInt32(0) != 0x52545353 || (v.ReadUInt32(4) >> 16) != 2) return State("kapali");
        long size = v.ReadUInt32(8), off = v.ReadUInt32(12), count = v.ReadUInt32(16);
        if (size < 284) return State("hata");
        double best = -1, ms = 0; string app = "";
        for (long i = 0; i < count; i++)
        {
            long e = off + i * size;
            if (e + 284 > v.Capacity) break;
            uint pid = v.ReadUInt32(e);
            if (pid == 0) continue;
            uint t0 = v.ReadUInt32(e + 268), t1 = v.ReadUInt32(e + 272), frames = v.ReadUInt32(e + 276), us = v.ReadUInt32(e + 280);
            uint span = unchecked(t1 - t0);
            int age = unchecked((int)(now - t1));
            if (t0 == 0 || span == 0 || frames == 0 || age > 3000 || age < -3000) continue;
            double fps = 1000.0 * frames / span;
            bool front = foreground != 0 && pid == foreground;
            if (!front && fps <= best) continue;
            best = fps; ms = us / 1000.0;
            byte[] n = new byte[260];
            v.ReadArray<byte>(e + 4, n, 0, 260);
            int z = Array.IndexOf(n, (byte)0);
            app = Encoding.Default.GetString(n, 0, z < 0 ? 260 : z);
            if (front) break;
        }
        if (best < 0) return State("bekliyor");
        app = app.Substring(app.LastIndexOfAny(new char[] { (char)92, '/' }) + 1);
        return Ok(app, best, ms);
    }

    // Veriyi 0,9 sn sakla: kac ekran acik olursa olsun LibreHardwareMonitor'a saniyede en cok bir istek gider
    static bool Fetch(out byte[] d, out bool z)
    {
        lock (_lock)
        {
            if ((DateTime.UtcNow - _at).TotalMilliseconds > 900)
            {
                _at = DateTime.UtcNow; _data = null;
                try
                {
                    HttpWebRequest r = (HttpWebRequest)WebRequest.Create(_src);
                    r.Proxy = null; r.Timeout = 4000; r.ReadWriteTimeout = 4000;
                    r.Headers["Accept-Encoding"] = "gzip";
                    using (HttpWebResponse a = (HttpWebResponse)r.GetResponse())
                    using (Stream i = a.GetResponseStream())
                    using (MemoryStream m = new MemoryStream())
                    {
                        i.CopyTo(m);
                        _gzip = Same(a.ContentEncoding, "gzip");
                        _data = m.ToArray();
                    }
                }
                catch (Exception) { }
                _at = DateTime.UtcNow;
            }
            d = _data; z = _gzip;
            return d != null;
        }
    }

    static void Send(Stream s, string status, string type, byte[] body, bool gzip)
    {
        string h = "HTTP/1.1 " + status + "\r\nContent-Type: " + type + "\r\nContent-Length: " + body.Length +
                   "\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\nConnection: close\r\n" +
                   (gzip ? "Content-Encoding: gzip\r\n" : "") + "\r\n";
        byte[] b = Encoding.ASCII.GetBytes(h);
        s.Write(b, 0, b.Length); s.Write(body, 0, body.Length); s.Flush();
    }
}

// Kadran penceresi: simge durumuna kucultunce ya da carpiya basinca saatin yanina gizlenir.
// "Kadran'i kapat" birlikte baslayan programlari da kapatir.
public class KadranPencere : Form
{
    static readonly Color Zemin = Color.FromArgb(16, 19, 18), Gri = Color.FromArgb(52, 60, 57), Yazi = Color.FromArgb(238, 242, 239), Soluk = Color.FromArgb(170, 181, 177), Vurgu = Color.FromArgb(0, 168, 136);
    readonly NotifyIcon simge = new NotifyIcon(); readonly TextBox adres = new TextBox(); readonly Label durum = new Label(); readonly string bilgi;
    bool cikis, soylendi;

    public KadranPencere(string ico, string mesaj)
    {
        bilgi = mesaj;
        Text = "Kadran"; BackColor = Zemin; ForeColor = Yazi; Font = new Font("Segoe UI", 9.5f);
        SuspendLayout();
        FormBorderStyle = FormBorderStyle.FixedSingle; MaximizeBox = false; StartPosition = FormStartPosition.CenterScreen; ClientSize = new Size(560, 356);
        try { Icon = new Icon(ico); } catch (Exception) { }

        Label bas = Yaz(Dil.T("w_calisiyor"), 74, 16, 466, 40, Yazi);
        try { PictureBox logo = new PictureBox(); logo.Image = new Icon(ico, 64, 64).ToBitmap(); logo.SizeMode = PictureBoxSizeMode.Zoom; logo.SetBounds(22, 12, 46, 46); Controls.Add(logo); } catch (Exception) { }
        bas.Font = new Font("Segoe UI", 18f, FontStyle.Bold);
        Yaz(Dil.T("w_adres"), 23, 66, 514, 22, Soluk);
        adres.SetBounds(24, 92, 512, 70); adres.Multiline = true; adres.ReadOnly = true; adres.BorderStyle = BorderStyle.None; adres.BackColor = Zemin; adres.ForeColor = Yazi; adres.TabStop = false;
        adres.Font = new Font("Segoe UI", 17f, FontStyle.Bold); Controls.Add(adres);
        durum.ForeColor = Soluk; durum.SetBounds(23, 168, 514, 92); Controls.Add(durum);
        Button ac = Dugme(Dil.T("w_ac"), 24, 196), gizle = Dugme(Dil.T("w_gizle"), 232, 132), kapat = Dugme(Dil.T("w_kapat"), 376, 160);
        gizle.BackColor = Vurgu; gizle.ForeColor = Color.FromArgb(8, 20, 17);
        ac.Click += delegate { Ac(); }; gizle.Click += delegate { Gizle(); }; kapat.Click += delegate { Cik(); };

        Imza.Ekle(this, 21, 320, 518);

        ContextMenuStrip m = new ContextMenuStrip();
        m.Items.Add(Dil.T("w_goster"), null, delegate { Goster(); }); m.Items.Add(Dil.T("w_ac"), null, delegate { Ac(); });
        m.Items.Add(new ToolStripSeparator()); m.Items.Add(Dil.T("w_kapat"), null, delegate { Cik(); });
        simge.Icon = Icon; simge.Text = Dil.T("w_calisiyor"); simge.ContextMenuStrip = m; simge.Visible = true;
        simge.MouseClick += delegate(object o, MouseEventArgs e) { if (e.Button == MouseButtons.Left) Goster(); };
        AutoScaleDimensions = new SizeF(96f, 96f); AutoScaleMode = AutoScaleMode.Dpi;
        ResumeLayout(false); PerformLayout();
        Yenile();
    }

    Label Yaz(string t, int x, int y, int w, int h, Color c) { Label l = new Label(); l.Text = t; l.ForeColor = c; l.SetBounds(x, y, w, h); Controls.Add(l); return l; }
    Button Dugme(string t, int x, int w)
    {
        Button b = new Button(); b.Text = t; b.FlatStyle = FlatStyle.Flat; b.FlatAppearance.BorderSize = 0; b.BackColor = Gri; b.ForeColor = Yazi; b.Cursor = Cursors.Hand;
        b.SetBounds(x, 268, w, 40); Controls.Add(b); return b;
    }

    public static List<string> Adresler()
    {
        List<string> l = new List<string>();
        foreach (NetworkInterface n in NetworkInterface.GetAllNetworkInterfaces())
        {
            if (n.OperationalStatus != OperationalStatus.Up || n.NetworkInterfaceType == NetworkInterfaceType.Loopback) continue;
            IPInterfaceProperties p = n.GetIPProperties(); bool kapi = false;
            foreach (GatewayIPAddressInformation g in p.GatewayAddresses) if (g.Address.AddressFamily == AddressFamily.InterNetwork && !g.Address.Equals(IPAddress.Any)) kapi = true;
            if (!kapi) continue;
            foreach (UnicastIPAddressInformation a in p.UnicastAddresses)
                if (a.Address.AddressFamily == AddressFamily.InterNetwork) l.Add("http://" + a.Address + ":" + KadranSunucu.Port);
        }
        return l;
    }

    // Ag degisince adres de degisebilir, pencere her acildiginda yeniden bakilir
    void Yenile()
    {
        List<string> l = new List<string>(); try { l = Adresler(); } catch (Exception) { }
        adres.Text = l.Count == 0 ? Dil.T("w_agyok") : string.Join("\r\n", l.GetRange(0, Math.Min(2, l.Count)).ToArray());
        durum.Text = bilgi;
    }

    void Goster() { Yenile(); Show(); WindowState = FormWindowState.Normal; Activate(); }

    void Gizle()
    {
        Hide();
        if (soylendi) return;
        soylendi = true; simge.ShowBalloonTip(4000, Dil.T("w_balon"), Dil.T("w_balon2"), ToolTipIcon.None);
    }

    static void Ac() { Imza.Git("http://localhost:" + KadranSunucu.Port + "/"); }

    void Cik() { cikis = true; simge.Visible = false; Hide(); KadranSunucu.Shutdown(); Close(); }

    protected override void OnResize(EventArgs e) { base.OnResize(e); if (WindowState == FormWindowState.Minimized && simge.Visible) Gizle(); }

    protected override void OnFormClosing(FormClosingEventArgs e)
    {
        if (!cikis && e.CloseReason == CloseReason.UserClosing) { e.Cancel = true; Gizle(); return; }
        simge.Visible = false; if (!cikis) KadranSunucu.Shutdown(); // Windows kapaniyor
        base.OnFormClosing(e);
    }

    // Kadran acikken yeniden baslatilirsa ikinci kopya acilmaz, ilk pencere one gelir
    static EventWaitHandle _cagri;
    public static bool IlkMi()
    {
        bool yeni; _cagri = new EventWaitHandle(false, EventResetMode.AutoReset, "KadranPencere", out yeni);
        if (!yeni) _cagri.Set();
        return yeni;
    }

    [DllImport("user32.dll")] static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] static extern bool ShowWindow(IntPtr w, int n);
    // Gizli baslatilan bir islemin ilk penceresini Windows da gizleyebilir, bu yuzden ayrica gosterilir
    protected override void OnShown(EventArgs e) { base.OnShown(e); try { ShowWindow(Handle, 5); } catch (Exception) { } Activate(); }
    [DllImport("shell32.dll", CharSet = CharSet.Unicode)] static extern int SetCurrentProcessExplicitAppUserModelID(string id);
    public static void Hazirla()
    {
        try { SetProcessDPIAware(); SetCurrentProcessExplicitAppUserModelID("isibilir.Kadran"); } catch (Exception) { }
        Application.EnableVisualStyles();
    }

    public static void Calistir(string ico, string mesaj)
    {
        KadranPencere p = new KadranPencere(ico, mesaj);
        IntPtr h = p.Handle;
        Thread t = new Thread(delegate() { while (true) { _cagri.WaitOne(); try { p.BeginInvoke((Action)p.Goster); } catch (Exception) { return; } } });
        t.IsBackground = true; if (_cagri != null) t.Start();
        Application.Run(p);
        Environment.Exit(0); // is nesnesi kapanir, PresentMon ve acik kaldiysa LibreHardwareMonitor da kapanir
    }

    public static void Uyar(string t) { MessageBox.Show(t, "Kadran", MessageBoxButtons.OK, MessageBoxIcon.Information); }
    public static bool Sor(string t) { return MessageBox.Show(t, "Kadran", MessageBoxButtons.YesNo, MessageBoxIcon.Question) == DialogResult.Yes; }
}
