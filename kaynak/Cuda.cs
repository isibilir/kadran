using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Globalization;
using System.Management;
using System.Runtime.InteropServices;
using System.Text;
using System.Threading;

// NVIDIA kartlarda CUDA bilgileri. Surucuyle gelen nvml.dll'den okunur, baska kartlarda hicbir sey calismaz.
// Yuzde ve bellek, CUDA kullanan programlarin toplamidir. Panel sormadikca okuma yapilmaz.
static class Cuda
{
    const int Bekle = 2000;

    [StructLayout(LayoutKind.Sequential)] struct Islem { public uint Pid; public ulong Bellek; public uint Gi, Ci; }
    [StructLayout(LayoutKind.Sequential)] struct Pay { public uint Pid; public ulong An; public uint Sm, Mem, Enc, Dec; }
    [StructLayout(LayoutKind.Sequential)] struct Oran { public uint Gpu, Mem; }

    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlInit_v2();
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlSystemGetCudaDriverVersion_v2(out int v);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetCount_v2(out uint n);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetHandleByIndex_v2(uint i, out IntPtr d);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetName(IntPtr d, byte[] ad, uint n);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetNumGpuCores(IntPtr d, out uint n);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetComputeRunningProcesses_v3(IntPtr d, ref uint n, [In, Out] Islem[] l);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetGraphicsRunningProcesses_v3(IntPtr d, ref uint n, [In, Out] Islem[] l);
    [DllImport("nvml.dll"), DefaultDllImportSearchPaths(DllImportSearchPath.System32)] static extern int nvmlDeviceGetProcessUtilization(IntPtr d, [In, Out] Pay[] l, ref uint n, ulong son);

    [DllImport("pdh.dll", CharSet = CharSet.Unicode)] static extern uint PdhOpenQuery(string kaynak, IntPtr veri, out IntPtr q);
    [DllImport("pdh.dll", CharSet = CharSet.Unicode)] static extern uint PdhAddEnglishCounter(IntPtr q, string yol, IntPtr veri, out IntPtr c);
    [DllImport("pdh.dll")] static extern uint PdhCollectQueryData(IntPtr q);
    [DllImport("pdh.dll")] static extern uint PdhCloseQuery(IntPtr q);
    [DllImport("pdh.dll", CharSet = CharSet.Unicode)] static extern uint PdhGetFormattedCounterArray(IntPtr c, uint bicim, ref uint boyut, out uint adet, IntPtr l);

    class Kart { public IntPtr H; public string Ad; public uint Cekirdek; public ulong Son; }

    static List<Kart> _kart; static string _surum = "";
    static readonly object _k = new object();
    static string _json = ""; static DateTime _an = DateTime.MinValue; static bool _okuyor;

    // ",\"cuda\":[...]" ya da bos yazi. Hemen doner, okuma arkada yapilir.
    public static string Json()
    {
        lock (_k)
        {
            if (!_okuyor && (DateTime.UtcNow - _an).TotalMilliseconds >= Bekle - 100)
            {
                _okuyor = true; _an = DateTime.UtcNow;
                ThreadPool.QueueUserWorkItem(delegate
                {
                    string j = "";
                    try { j = Oku(); } catch (Exception) { }
                    lock (_k) { _json = j; _okuyor = false; }
                });
            }
            return _json;
        }
    }

    static void Baslat()
    {
        _kart = new List<Kart>();
        int v; uint n;
        if (nvmlInit_v2() != 0) return;
        if (nvmlSystemGetCudaDriverVersion_v2(out v) == 0) _surum = (v / 1000) + "." + (v % 1000 / 10);
        if (nvmlDeviceGetCount_v2(out n) != 0) return;
        for (uint i = 0; i < n; i++)
        {
            Kart k = new Kart(); byte[] ad = new byte[96];
            if (nvmlDeviceGetHandleByIndex_v2(i, out k.H) != 0 || nvmlDeviceGetName(k.H, ad, 96) != 0) continue;
            k.Ad = Encoding.ASCII.GetString(ad).Split('\0')[0];
            try { uint c; if (nvmlDeviceGetNumGpuCores(k.H, out c) == 0) k.Cekirdek = c; } catch (EntryPointNotFoundException) { } // eski surucu
            _kart.Add(k);
        }
    }

    static string Oku()
    {
        if (_kart == null) Baslat(); // nvml.dll yoksa hata verir, liste bos kalir ve bir daha denenmez
        if (_kart.Count == 0) return "";
        List<string> o = new List<string>();
        foreach (Kart k in _kart)
        {
            List<string> ad = new List<string>(); int baska = 0;
            HashSet<uint> pid = Kullanan(k, ad, ref baska);
            double u = -1, m = -1;
            if (pid.Count > 0)
            {
                u = NvmlPay(k, pid);
                double s; Sayac(pid, out s, out m);
                if (u < 0) u = s;
            }
            else if (_kart.Count == 1) SayacKapat();
            StringBuilder b = new StringBuilder("{\"ad\":\"" + Temiz(k.Ad) + "\",\"v\":\"" + _surum + "\",\"n\":" + k.Cekirdek + ",\"d\":" + baska + ",\"p\":[");
            for (int i = 0; i < ad.Count; i++) b.Append(i > 0 ? "," : "").Append("\"" + Temiz(ad[i]) + "\"");
            b.Append("]");
            if (u >= 0) b.Append(",\"u\":" + Math.Min(100, u).ToString("F0", CultureInfo.InvariantCulture));
            if (m >= 0) b.Append(",\"m\":" + m.ToString("F0", CultureInfo.InvariantCulture));
            o.Add(b.Append("}").ToString());
        }
        return ",\"cuda\":[" + string.Join(",", o.ToArray()) + "]";
    }

    static string Temiz(string s)
    {
        StringBuilder b = new StringBuilder();
        foreach (char c in s) if (c >= ' ' && c != '"' && c != (char)92) b.Append(c);
        return b.ToString();
    }

    // ---- hangi programlar ----
    // Yerel yapay zeka ve hesap programlari. Yazi, programin yolunda ya da komut satirinda aranir, ilk eslesen kullanilir.
    static readonly string[] Yerel = {
        "comfyui|ComfyUI", "webui-forge|SD WebUI Forge", "webui_forge|SD WebUI Forge", "stable-diffusion-webui|SD WebUI", "fooocus|Fooocus",
        "invokeai|InvokeAI", "text-generation-webui|Text Generation WebUI", "kohya|Kohya", "chatrtx|ChatRTX", "gpt4all|GPT4All",
        "koboldcpp|KoboldCpp", "lm studio|LM Studio", "lm-studio|LM Studio", "lmstudio|LM Studio", "ollama|Ollama",
        "/programs/jan/|Jan", "/jan/data/|Jan", "anythingllm|AnythingLLM", "whisper|Whisper", "vllm|vLLM", "ipykernel|Jupyter",
        "topaz|Topaz", "llama-server|llama.cpp", "llama-cli|llama.cpp", "fahcore|Folding@home", "matlab|MATLAB" };
    static readonly Dictionary<uint, string> _ad = new Dictionary<uint, string>();
    static readonly Dictionary<uint, DateTime> _bakildi = new Dictionary<uint, DateTime>(); // nvcuda yuklu degildi, ne zaman bakildi
    static readonly HashSet<uint> _yuklu = new HashSet<uint>();

    // Windows, ekran kartini kullanan hemen her programi hem grafik hem hesap listesinde gosterir.
    // Yalnizca hesap listesinde olan CUDA kullaniyordur. Ikisinde birden olanlardan yalnizca bilinen video, 3D ve yapay zeka programlarinin
    // nvcuda yukleyip yuklemedigine bakilir. Oyunlara ve obur programlara dokunulmaz.
    static HashSet<uint> Kullanan(Kart k, List<string> ad, ref int baska)
    {
        HashSet<uint> o = new HashSet<uint>(), grafik = new HashSet<uint>(), var = new HashSet<uint>();
        foreach (Islem i in Liste(k, false)) grafik.Add(i.Pid);
        foreach (Islem i in Liste(k, true)) var.Add(i.Pid);
        _yuklu.IntersectWith(var);
        foreach (uint p in new List<uint>(_ad.Keys)) if (!var.Contains(p)) _ad.Remove(p);
        foreach (uint p in var)
        {
            string n;
            try { using (Process s = Process.GetProcessById((int)p)) n = s.ProcessName; } catch (Exception) { continue; }
            string[] t = KadranSunucu.ToolOf(n); string g = t != null ? t[2] : AdiNe(p, n);
            if (grafik.Contains(p) && (g == null || !Yuklu(p))) continue;
            o.Add(p);
            if (g == null) baska++; else if (!ad.Contains(g)) ad.Add(g);
        }
        return o;
    }

    // ComfyUI gibi programlar Windows'ta "python" olarak calisir. Asil ad, python'un ve onu baslatan iki programin yolundan bulunur.
    static string AdiNe(uint pid, string n)
    {
        string a; if (_ad.TryGetValue(pid, out a)) return a;
        bool py = n.StartsWith("python", StringComparison.OrdinalIgnoreCase);
        string yol = KadranSunucu.PathOf(pid) ?? n;
        a = Esle(yol);
        if (a == null && py)
        {
            uint p = pid;
            for (int i = 0; i < 3 && a == null && p > 4; i++) a = Esle(Komut(ref p));
            if (a == null) a = "Python";
        }
        _ad[pid] = a;
        return a;
    }

    static string Esle(string s)
    {
        s = s.Replace((char)92, '/').ToLowerInvariant();
        foreach (string y in Yerel) { string[] p = y.Split('|'); if (s.Contains(p[0])) return p[1]; }
        return null;
    }

    // Programin yolu ve komut satiri. pid, onu baslatan program olarak degisir.
    static string Komut(ref uint pid)
    {
        string s = ""; uint ust = 0;
        try
        {
            using (ManagementObjectSearcher a = new ManagementObjectSearcher("SELECT ParentProcessId,ExecutablePath,CommandLine FROM Win32_Process WHERE ProcessId=" + pid))
            using (ManagementObjectCollection l = a.Get())
                foreach (ManagementBaseObject o in l)
                    using (o) { s = o["ExecutablePath"] + " " + o["CommandLine"]; ust = Convert.ToUInt32(o["ParentProcessId"]); }
        }
        catch (Exception) { }
        pid = ust;
        return s;
    }

    static bool Yuklu(uint pid)
    {
        if (_yuklu.Contains(pid)) return true;
        DateTime d, now = DateTime.UtcNow;
        if (_bakildi.TryGetValue(pid, out d) && (now - d).TotalSeconds < 10) return false;
        if (_bakildi.Count > 50) _bakildi.Clear();
        _bakildi[pid] = now;
        try
        {
            using (Process p = Process.GetProcessById((int)pid))
                foreach (ProcessModule m in p.Modules)
                    if (m.ModuleName.StartsWith("nvcuda", StringComparison.OrdinalIgnoreCase)) { _yuklu.Add(pid); return true; }
        }
        catch (Exception) { }
        return false;
    }

    static List<Islem> Liste(Kart k, bool hesap)
    {
        Islem[] l = new Islem[256]; uint n = 256;
        List<Islem> o = new List<Islem>();
        int r = hesap ? nvmlDeviceGetComputeRunningProcesses_v3(k.H, ref n, l) : nvmlDeviceGetGraphicsRunningProcesses_v3(k.H, ref n, l);
        if (r == 0) for (int i = 0; i < n && i < l.Length; i++) o.Add(l[i]);
        return o;
    }

    // ---- ne kadar ----
    // Surucunun program basina olctugu yuzde. Desteklenmiyorsa -1 doner ve Windows sayaci kullanilir.
    static double NvmlPay(Kart k, HashSet<uint> pid)
    {
        Pay[] l = new Pay[256]; uint n = 256;
        int r; try { r = nvmlDeviceGetProcessUtilization(k.H, l, ref n, k.Son); } catch (EntryPointNotFoundException) { return -1; }
        if (r != 0) return -1;
        Dictionary<uint, Pay> son = new Dictionary<uint, Pay>(); // her programin en yeni ornegi
        for (int i = 0; i < n && i < l.Length; i++)
        {
            Pay e; if (l[i].An > k.Son) k.Son = l[i].An;
            if (pid.Contains(l[i].Pid) && l[i].Sm <= 100 && (!son.TryGetValue(l[i].Pid, out e) || l[i].An > e.An)) son[l[i].Pid] = l[i];
        }
        if (son.Count == 0) return -1;
        double t = 0; foreach (Pay p in son.Values) t += p.Sm;
        return t;
    }

    // Gorev Yoneticisi'nin de kullandigi "GPU Engine" ve "GPU Process Memory" sayaclari
    static IntPtr _q; static string _qPid = "";
    static readonly List<IntPtr> _cYuk = new List<IntPtr>(), _cBel = new List<IntPtr>();

    static void SayacKapat()
    {
        if (_q != IntPtr.Zero) PdhCloseQuery(_q);
        _q = IntPtr.Zero; _qPid = ""; _cYuk.Clear(); _cBel.Clear();
    }

    static void Sayac(HashSet<uint> pid, out double yuk, out double bellek)
    {
        yuk = bellek = -1;
        List<uint> s = new List<uint>(pid); s.Sort();
        string anahtar = string.Join(",", s.ConvertAll<string>(delegate(uint x) { return x.ToString(); }).ToArray());
        if (anahtar != _qPid)
        {
            SayacKapat();
            if (PdhOpenQuery(null, IntPtr.Zero, out _q) != 0) { _q = IntPtr.Zero; return; }
            _qPid = anahtar;
            foreach (uint p in s)
            {
                IntPtr c;
                if (PdhAddEnglishCounter(_q, "\\GPU Engine(pid_" + p + "_*)\\Utilization Percentage", IntPtr.Zero, out c) == 0) _cYuk.Add(c);
                if (PdhAddEnglishCounter(_q, "\\GPU Process Memory(pid_" + p + "_*)\\Dedicated Usage", IntPtr.Zero, out c) == 0) _cBel.Add(c);
            }
        }
        if (_q == IntPtr.Zero || PdhCollectQueryData(_q) != 0) return;
        // Programlarin ayni motordaki paylari toplanir, en yogun motor yazilir. Kopyalama ve video motorlari CUDA yuku degildir.
        Dictionary<string, double> motor = new Dictionary<string, double>();
        foreach (IntPtr c in _cYuk)
            foreach (KeyValuePair<string, double> v in Degerler(c))
            {
                int i = v.Key.IndexOf("_luid_", StringComparison.OrdinalIgnoreCase); string m = i < 0 ? v.Key : v.Key.Substring(i), a = m.ToLowerInvariant();
                if (a.Contains("engtype_copy") || a.Contains("engtype_video")) continue;
                double t; motor.TryGetValue(m, out t); motor[m] = t + v.Value;
            }
        foreach (double d in motor.Values) yuk = Math.Max(yuk, d);
        foreach (IntPtr c in _cBel) foreach (KeyValuePair<string, double> v in Degerler(c)) bellek = Math.Max(0, bellek) + v.Value;
    }

    static List<KeyValuePair<string, double>> Degerler(IntPtr c)
    {
        List<KeyValuePair<string, double>> o = new List<KeyValuePair<string, double>>();
        uint boyut = 0, n;
        if (PdhGetFormattedCounterArray(c, 0x200, ref boyut, out n, IntPtr.Zero) != 0x800007D2 || boyut == 0) return o; // PDH_FMT_DOUBLE, PDH_MORE_DATA
        IntPtr b = Marshal.AllocHGlobal((int)boyut);
        try
        {
            if (PdhGetFormattedCounterArray(c, 0x200, ref boyut, out n, b) != 0) return o;
            const int adim = 24, deger = 8; // ad, durum, double (32 ve 64 bitte ayni yerlesim)
            for (int i = 0; i < n; i++)
            {
                IntPtr e = new IntPtr(b.ToInt64() + i * adim);
                int durum = Marshal.ReadInt32(e, deger);
                if (durum != 0 && durum != 1) continue;
                o.Add(new KeyValuePair<string, double>(Marshal.PtrToStringUni(Marshal.ReadIntPtr(e)), BitConverter.Int64BitsToDouble(Marshal.ReadInt64(e, deger + 8))));
            }
        }
        finally { Marshal.FreeHGlobal(b); }
        return o;
    }
}
