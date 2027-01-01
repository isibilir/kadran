using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.IO.Compression;
using System.Net;
using System.Security.Cryptography;
using System.Text;
using System.Threading;
using System.Windows.Forms;
using Microsoft.Win32;

// Surumler sabittir, inen dosya SHA-256 ile dogrulanir. Yeni surume gecerken adresi ve ozeti birlikte degistir.
public class Paket
{
    public string Anahtar, Ad, Ne, Lisans, Adres, Ozet, Klasor, Dosya;
    public long Boyut; public double Mb;
    public string Aciklama { get { return Dil.T(Ne) + " " + Dil.MB(Mb) + ", " + Lisans; } }
}

public static class Is
{
    public static string Kok, Araclar;

    public static readonly Paket PawnIO = new Paket { Anahtar = "PawnIO", Ad = "PawnIO 2.1.0", Ne = "k_pawn",
        Mb = 3.1, Lisans = "GPL 2.0", Adres = "https://github.com/namazso/PawnIO.Setup/releases/download/2.1.0/PawnIO_setup.exe",
        Ozet = "a3a46226c5e2824f4cdd42be0eecbabfc672c86f7889710f5ab1e6ad385b47a0", Dosya = "PawnIO_setup.exe", Boyut = 3225016 };
    public static readonly Paket Lhm = new Paket { Anahtar = "LibreHardwareMonitor", Ad = "LibreHardwareMonitor 0.9.6", Ne = "k_lhm",
        Mb = 6.6, Lisans = "MPL 2.0", Adres = "https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/download/v0.9.6/LibreHardwareMonitor.zip",
        Ozet = "086d9f1b5a99e643edc2cfaaac16051685b551e4c5ac0b32a57c58c0e529c001", Klasor = "LibreHardwareMonitor", Dosya = "LibreHardwareMonitor.exe", Boyut = 6900000 };
    public static readonly Paket Pm = new Paket { Anahtar = "PresentMon", Ad = "PresentMon 2.6.1", Ne = "k_pm",
        Mb = 1, Lisans = "MIT", Adres = "https://github.com/GameTechDev/PresentMon/releases/download/v2.6.1/PresentMon-2.6.1-x64.exe",
        Ozet = "809c339627136cb618b1c702a330045614d90bed42a9a4c74f0d817d8142845a", Klasor = "", Dosya = "PresentMon-2.6.1-x64.exe", Boyut = 1000000 };

    // ---- Kullanicinin gosterdigi yerler: araclar/yerler.txt, her satir ad=yol ----
    static string YerDosyasi { get { return Path.Combine(Araclar, "yerler.txt"); } }

    public static string YerOku(string ad)
    {
        try
        {
            foreach (string s in File.ReadAllLines(YerDosyasi, Encoding.UTF8))
                if (s.StartsWith(ad + "=", StringComparison.Ordinal)) { string y = s.Substring(ad.Length + 1).Trim(); return File.Exists(y) ? y : null; }
        }
        catch (IOException) { }
        return null;
    }

    public static void YerYaz(string ad, string yol)
    {
        List<string> l = new List<string>();
        if (File.Exists(YerDosyasi)) foreach (string s in File.ReadAllLines(YerDosyasi, Encoding.UTF8)) if (!s.StartsWith(ad + "=", StringComparison.Ordinal)) l.Add(s);
        if (yol != null) l.Add(ad + "=" + yol);
        Directory.CreateDirectory(Araclar);
        File.WriteAllLines(YerDosyasi, l.ToArray(), new UTF8Encoding(true));
    }

    public static string KendiYolu(Paket p) { return Path.Combine(Path.Combine(Araclar, p.Klasor), p.Dosya); }

    // Gosterilen dosya ise yaramiyorsa nedenini, yariyorsa null verir
    public static string Denetle(Paket p, string yol)
    {
        if (p == Lhm)
        {
            if (!string.Equals(Path.GetFileName(yol), "LibreHardwareMonitor.exe", StringComparison.OrdinalIgnoreCase)) return Dil.T("k_lhmsec");
            return null;
        }
        // Intel'in pencereli PresentMon uygulamasi ve 1.x surumleri Kadran'in kullandigi secenekleri tanimaz
        if (new FileInfo(yol).Length > 50000000 || !Icerir(File.ReadAllBytes(yol), "--no_track_gpu")) return Dil.T("k_pmsec");
        return null;
    }

    static bool Icerir(byte[] d, string s)
    {
        foreach (byte[] a in new byte[][] { Encoding.ASCII.GetBytes(s), Encoding.Unicode.GetBytes(s) })
            for (int i = 0; i <= d.Length - a.Length; i++)
            {
                int j = 0;
                while (j < a.Length && d[i + j] == a[j]) j++;
                if (j == a.Length) return true;
            }
        return false;
    }

    public static Version PawnSurum()
    {
        foreach (RegistryView g in new RegistryView[] { RegistryView.Registry64, RegistryView.Registry32 })
        {
            try
            {
                using (RegistryKey k = RegistryKey.OpenBaseKey(RegistryHive.LocalMachine, g))
                using (RegistryKey u = k.OpenSubKey("SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\PawnIO"))
                {
                    Version v;
                    if (u != null && Version.TryParse(u.GetValue("DisplayVersion") as string, out v)) return v;
                }
            }
            catch (Exception) { }
        }
        return null;
    }

    // ---- Indirme ----
    static string Indir(Paket p, Action<int> ilerleme)
    {
        Directory.CreateDirectory(Araclar);
        string g = Path.Combine(Araclar, "indirilen-" + Path.GetFileName(new Uri(p.Adres).AbsolutePath));
        try
        {
            HttpWebRequest r = (HttpWebRequest)WebRequest.Create(p.Adres);
            r.UserAgent = "Kadran-kurulum"; r.Timeout = 30000; r.ReadWriteTimeout = 30000;
            using (WebResponse a = r.GetResponse())
            using (Stream i = a.GetResponseStream())
            using (FileStream o = File.Create(g))
            {
                long toplam = a.ContentLength > 0 ? a.ContentLength : p.Boyut, n = 0; byte[] b = new byte[65536]; int k;
                while ((k = i.Read(b, 0, b.Length)) > 0) { o.Write(b, 0, k); n += k; ilerleme((int)Math.Min(100, n * 100 / toplam)); }
            }
            string h;
            using (SHA256 s = SHA256.Create()) using (FileStream f = File.OpenRead(g)) h = BitConverter.ToString(s.ComputeHash(f)).Replace("-", "").ToLowerInvariant();
            if (h != p.Ozet) throw new InvalidDataException(Dil.T("k_ozet"));
            return g;
        }
        catch { Sil(g); throw; }
    }

    static void Sil(string y)
    {
        try { if (File.Exists(y)) File.Delete(y); else if (Directory.Exists(y)) Directory.Delete(y, true); } catch (Exception) { }
    }

    public static void Kur(Paket p, Action<int> ilerleme, Action<string> durum)
    {
        string g = Indir(p, ilerleme), ac = Path.Combine(Araclar, "acilan"), hedef = Path.Combine(Araclar, p.Klasor);
        try
        {
            durum(Dil.T("k_yerles"));
            if (g.EndsWith(".zip"))
            {
                Sil(ac); ZipFile.ExtractToDirectory(g, ac);
                if (!File.Exists(Path.Combine(ac, p.Dosya))) throw new InvalidDataException(Dil.F("k_zip", p.Dosya));
                Kopyala(ac, hedef); // ayar dosyasi gibi fazladan dosyalara dokunulmaz
            }
            else File.Copy(g, KendiYolu(p), true);
        }
        finally { Sil(g); Sil(ac); }
    }

    static void Kopyala(string a, string b)
    {
        Directory.CreateDirectory(b);
        foreach (string f in Directory.GetFiles(a)) File.Copy(f, Path.Combine(b, Path.GetFileName(f)), true);
        foreach (string d in Directory.GetDirectories(a)) Kopyala(d, Path.Combine(b, Path.GetFileName(d)));
    }

    public static void KurPawn(Action<int> ilerleme, Action<string> durum)
    {
        string g = Indir(PawnIO, ilerleme);
        try
        {
            durum(Dil.T("k_pawnkur"));
            ProcessStartInfo i = new ProcessStartInfo(g, "-install -silent"); i.UseShellExecute = true; i.Verb = "runas";
            using (Process s = Process.Start(i)) s.WaitForExit();
            if (PawnSurum() == null) throw new InvalidOperationException(Dil.T("k_pawnhata"));
        }
        finally { Sil(g); }
    }

    // ---- Guvenlik duvari ve kisayol ----
    static int Netsh(string arg, bool yonetici)
    {
        ProcessStartInfo i = new ProcessStartInfo("netsh", arg); i.WindowStyle = ProcessWindowStyle.Hidden;
        if (yonetici) { i.UseShellExecute = true; i.Verb = "runas"; } else { i.UseShellExecute = false; i.CreateNoWindow = true; i.RedirectStandardOutput = true; }
        using (Process s = Process.Start(i)) { if (!yonetici) s.StandardOutput.ReadToEnd(); s.WaitForExit(); return s.ExitCode; }
    }
    public static bool IzinVar() { try { return Netsh("advfirewall firewall show rule name=\"Kadran\"", false) == 0; } catch (Exception) { return false; } }
    public static void IzinVer()
    {
        if (Netsh("advfirewall firewall add rule name=\"Kadran\" dir=in action=allow protocol=TCP localport=8090 remoteip=localsubnet profile=private", true) != 0)
            throw new InvalidOperationException(Dil.T("k_izinhata"));
    }

    static string KisayolYolu { get { return Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory), "Kadran.lnk"); } }
    // Eski bir surumun ya da baska bir klasorun kisayolu sayilmaz, yenisiyle degistirilir
    public static bool KisayolVar()
    {
        if (!File.Exists(KisayolYolu)) return false;
        try
        {
            Type t = Type.GetTypeFromProgID("WScript.Shell"); object w = Activator.CreateInstance(t);
            object k = t.InvokeMember("CreateShortcut", System.Reflection.BindingFlags.InvokeMethod, null, w, new object[] { KisayolYolu });
            return string.Equals(k.GetType().InvokeMember("TargetPath", System.Reflection.BindingFlags.GetProperty, null, k, null) as string, Path.Combine(Kok, "Kadran.exe"), StringComparison.OrdinalIgnoreCase);
        }
        catch (Exception) { return true; }
    }
    public static void Kisayol()
    {
        Type t = Type.GetTypeFromProgID("WScript.Shell"); object w = Activator.CreateInstance(t);
        System.Reflection.BindingFlags cagir = System.Reflection.BindingFlags.InvokeMethod, yaz = System.Reflection.BindingFlags.SetProperty;
        object k = t.InvokeMember("CreateShortcut", cagir, null, w, new object[] { KisayolYolu }); Type kt = k.GetType();
        kt.InvokeMember("TargetPath", yaz, null, k, new object[] { Path.Combine(Kok, "Kadran.exe") });
        kt.InvokeMember("WorkingDirectory", yaz, null, k, new object[] { Kok });
        kt.InvokeMember("IconLocation", yaz, null, k, new object[] { Path.Combine(Kok, "Kadran.exe") + ",0" });
        kt.InvokeMember("Save", cagir, null, k, null);
    }
}

// Bir kurulum adimi: onay kutusu, aciklama, durum ve varsa Dil.T("k_benvar") dugmesi
class Satir : Panel
{
    public readonly CheckBox Kutu = new CheckBox(); public readonly Label Durum = new Label(); public readonly Label Aciklama = new Label();
    public Button Goster; public int Yuzde = -1; public Paket P; public string Secilen; public bool Hazir;
    public Satir(string ad, string ne, bool dugme)
    {
        BackColor = Renk.Kart; Height = 78; Dock = DockStyle.Top;
        Kutu.Text = ad; Kutu.Checked = true; Kutu.Font = new Font("Segoe UI", 11f, FontStyle.Bold); Kutu.ForeColor = Renk.Yazi; Kutu.AutoSize = true; Kutu.Location = new Point(16, 10);
        Aciklama.Text = ne; Aciklama.ForeColor = Renk.Soluk; Aciklama.AutoSize = false; Aciklama.AutoEllipsis = true;
        Durum.ForeColor = Renk.Soluk; Durum.AutoSize = false; Durum.TextAlign = ContentAlignment.MiddleRight; Durum.AutoEllipsis = true;
        Controls.Add(Durum); Controls.Add(Kutu); Controls.Add(Aciklama);
        if (dugme) { Goster = Renk.Dugme(Dil.T("k_benvar")); Controls.Add(Goster); }
    }
    protected override void OnLayout(LayoutEventArgs e)
    {
        base.OnLayout(e);
        float k; using (Graphics g = CreateGraphics()) k = g.DpiX / 96f; int sag = Width - (int)(16 * k), gw = Goster == null ? 0 : (int)(124 * k);
        if (Goster != null) Goster.SetBounds(sag - gw, (Height - (int)(32 * k)) / 2, gw, (int)(32 * k));
        int son = sag - (gw > 0 ? gw + (int)(12 * k) : 0), x = (int)(36 * k);
        Aciklama.SetBounds(x, (int)(38 * k), son - x, (int)(24 * k));
        int d = Kutu.Right + 8; Durum.SetBounds(d, (int)(10 * k), Math.Max(10, son - d), (int)(24 * k));
    }
    protected override void OnPaint(PaintEventArgs e)
    {
        base.OnPaint(e);
        if (Yuzde < 0) return;
        using (SolidBrush a = new SolidBrush(Renk.Cizgi)) e.Graphics.FillRectangle(a, 0, Height - 4, Width, 4);
        using (SolidBrush a = new SolidBrush(Renk.Vurgu)) e.Graphics.FillRectangle(a, 0, Height - 4, Width * Yuzde / 100, 4);
    }
    public void Yaz(string s, Color c) { Durum.Text = s; Durum.ForeColor = c; }
}

static class Renk
{
    public static readonly Color Zemin = Color.FromArgb(16, 19, 18), Kart = Color.FromArgb(29, 35, 33), Cizgi = Color.FromArgb(52, 60, 57), Yazi = Color.FromArgb(238, 242, 239),
        Soluk = Color.FromArgb(170, 181, 177), Vurgu = Color.FromArgb(0, 168, 136), Tamam = Color.FromArgb(75, 205, 170), Hata = Color.FromArgb(255, 139, 122);
    public static Button Dugme(string t)
    {
        Button b = new Button(); b.Text = t; b.FlatStyle = FlatStyle.Flat; b.BackColor = Cizgi; b.ForeColor = Yazi; b.FlatAppearance.BorderSize = 0; b.UseVisualStyleBackColor = false; b.Cursor = Cursors.Hand;
        return b;
    }
}

public class KurPencere : Form
{
    readonly Satir pawn, lhm, pm, izin, kisayol; readonly Button kur = Renk.Dugme(Dil.T("k_kur")), kapat = Renk.Dugme(Dil.T("k_kapat")); readonly ComboBox dil = new ComboBox(); readonly Label not = new Label();
    readonly Satir[] hepsi; bool calisiyor, bitti; public bool Yeniden; // dil degisince pencere yeni dille bastan acilir

    public KurPencere()
    {
        Text = Dil.T("k_baslik"); BackColor = Renk.Zemin; ForeColor = Renk.Yazi; Font = new Font("Segoe UI", 9.5f);
        SuspendLayout();
        FormBorderStyle = FormBorderStyle.FixedSingle; MaximizeBox = false; StartPosition = FormStartPosition.CenterScreen; ClientSize = new Size(700, 664);

        try { Icon = new Icon(Path.Combine(Path.Combine(Is.Kok, "uygulama"), "kadran.ico")); } catch (Exception) { }
        Label bas = new Label(); bas.Text = Dil.T("k_baslik"); bas.Font = new Font("Segoe UI", 20f, FontStyle.Bold); bas.AutoSize = true; bas.Location = new Point(74, 14);
        try { PictureBox logo = new PictureBox(); logo.Image = new Icon(Path.Combine(Path.Combine(Is.Kok, "uygulama"), "kadran.ico"), 64, 64).ToBitmap(); logo.SizeMode = PictureBoxSizeMode.Zoom; logo.SetBounds(22, 8, 46, 46); Controls.Add(logo); } catch (Exception) { }
        Label alt = new Label(); alt.Text = Dil.T("k_alt");
        alt.ForeColor = Renk.Soluk; alt.SetBounds(24, 58, 652, 40);

        pawn = new Satir(Is.PawnIO.Ad, Is.PawnIO.Aciklama, false); pawn.P = Is.PawnIO;
        lhm = new Satir(Is.Lhm.Ad, Is.Lhm.Aciklama, true); lhm.P = Is.Lhm;
        pm = new Satir(Is.Pm.Ad, Is.Pm.Aciklama, true); pm.P = Is.Pm;
        izin = new Satir(Dil.T("k_izin"), Dil.T("k_izin2"), false);
        kisayol = new Satir(Dil.T("k_kis"), Dil.T("k_kis2"), false);
        hepsi = new Satir[] { pawn, lhm, pm, izin, kisayol };
        dil.DropDownStyle = ComboBoxStyle.DropDownList; dil.FlatStyle = FlatStyle.Flat; dil.BackColor = Renk.Cizgi; dil.ForeColor = Renk.Yazi; dil.SetBounds(530, 22, 150, 30); dil.AccessibleName = "Language";
        foreach (KeyValuePair<string, string> k in Dil.Adlar) { dil.Items.Add(k.Value); if (k.Key == Dil.Kod) dil.SelectedIndex = dil.Items.Count - 1; }
        dil.SelectedIndexChanged += delegate { DilSec(Dil.Adlar[dil.SelectedIndex].Key); };
        Controls.Add(dil);
        int y = 104;
        foreach (Satir s in hepsi) { s.Dock = DockStyle.None; s.SetBounds(20, y, 660, 78); y += 86; Controls.Add(s); s.Kutu.CheckedChanged += delegate { Ozetle(); }; }
        lhm.Goster.Click += delegate { YerSec(lhm); }; pm.Goster.Click += delegate { YerSec(pm); };

        not.ForeColor = Renk.Soluk; not.SetBounds(22, 546, 370, 76); not.TextAlign = ContentAlignment.MiddleLeft;
        kapat.SetBounds(404, 564, 110, 40); kur.SetBounds(524, 564, 156, 40); kur.BackColor = Renk.Vurgu; kur.ForeColor = Color.FromArgb(8, 20, 17); kur.Font = new Font("Segoe UI", 10.5f, FontStyle.Bold);
        kapat.Click += delegate { Close(); }; kur.Click += delegate { if (bitti) Baslat(); else Calis(); };
        Controls.Add(bas); Controls.Add(alt); Controls.Add(not); Controls.Add(kapat); Controls.Add(kur);
        Imza.Ekle(this, 21, 628, 658);
        AcceptButton = kur;
        FormClosing += delegate(object o, FormClosingEventArgs e) { if (calisiyor && e.CloseReason == CloseReason.UserClosing) { e.Cancel = true; not.Text = Dil.T("k_suruyor"); } };
        AutoScaleDimensions = new SizeF(96f, 96f); AutoScaleMode = AutoScaleMode.Dpi;
        ResumeLayout(false); PerformLayout();
        Yokla(); Ozetle();
    }

    void DilSec(string k)
    {
        try { Is.YerYaz("dil", k); } catch (Exception) { }
        Dil.Kod = k; Yeniden = true; Close();
    }

    static void Var(Satir s, string t) { s.Hazir = true; s.Kutu.Checked = true; s.Kutu.AutoCheck = false; s.Yuzde = -1; s.Yaz(t, Renk.Tamam); s.Invalidate(); }

    void Yokla()
    {
        Version v = Is.PawnSurum();
        if (v != null && v.Major >= 2) Var(pawn, Dil.T("k_kurulu")); else if (v != null) pawn.Yaz(Dil.T("k_eski"), Renk.Soluk);
        foreach (Satir s in new Satir[] { lhm, pm })
        {
            string yer = Is.YerOku(s.P.Anahtar);
            if (yer != null) { s.Secilen = yer; Var(s, Dil.F("k_seninki", yer)); } else if (File.Exists(Is.KendiYolu(s.P))) Var(s, Dil.T("k_kurulu"));
        }
        if (Is.IzinVar()) Var(izin, Dil.T("k_izinvar"));
        if (Is.KisayolVar()) Var(kisayol, Dil.T("k_var"));
    }

    void Ozetle()
    {
        if (calisiyor) return;
        bool lh = lhm.Hazir || lhm.Kutu.Checked, is_ = false;
        foreach (Satir s in hepsi) if (!s.Hazir && s.Kutu.Checked) is_ = true;
        bitti = !is_ && lhm.Hazir;
        kur.Text = bitti ? Dil.T("k_baslat") : Dil.T("k_kur"); kur.Enabled = bitti || is_;
        not.ForeColor = Renk.Soluk;
        if (!lh) not.Text = Dil.T("k_lhmsiz");
        else if (bitti) not.Text = Dil.T("k_hazir");
        else if (!pawn.Hazir && !pawn.Kutu.Checked) not.Text = Dil.T("k_pawnsiz");
        else if (!izin.Hazir && !izin.Kutu.Checked) not.Text = Dil.T("k_izinsiz");
        else if (pawn.Hazir && izin.Hazir) not.Text = "";
        else not.Text = Dil.T("k_ister");
    }

    void YerSec(Satir s)
    {
        using (OpenFileDialog d = new OpenFileDialog())
        {
            d.Title = Dil.F("k_nerede", s.P.Anahtar); d.CheckFileExists = true;
            d.Filter = s == lhm ? "LibreHardwareMonitor|LibreHardwareMonitor.exe" : "PresentMon|PresentMon*.exe";
            if (d.ShowDialog(this) != DialogResult.OK) return;
            Kullan(s, d.FileName);
        }
    }

    public void Kullan(bool l, string yol) { Kullan(l ? lhm : pm, yol); }
    void Kullan(Satir s, string yol)
    {
        try
        {
            string neden = Is.Denetle(s.P, yol);
            if (neden != null) { s.Yaz(Dil.T("k_uygunsuz"), Renk.Hata); not.Text = neden; not.ForeColor = Renk.Hata; return; }
            Is.YerYaz(s.P.Anahtar, yol); s.Secilen = yol; Var(s, Dil.F("k_seninki", yol)); Ozetle();
            if (s == lhm) not.Text = Dil.T("k_web");
        }
        catch (Exception e) { s.Yaz(Dil.T("k_kayit"), Renk.Hata); not.Text = e.Message; not.ForeColor = Renk.Hata; }
    }

    void Arayuz(Action a) { if (IsHandleCreated && !IsDisposed) BeginInvoke(a); }

    public void Calis()
    {
        calisiyor = true; kur.Enabled = kapat.Enabled = dil.Enabled = false; not.ForeColor = Renk.Soluk; not.Text = Dil.T("k_kuruluyor");
        List<Satir> sira = new List<Satir>();
        foreach (Satir s in hepsi) { if (!s.Hazir && s.Kutu.Checked) { sira.Add(s); s.Yaz(Dil.T("k_sirada"), Renk.Soluk); } s.Kutu.AutoCheck = false; if (s.Goster != null) s.Goster.Enabled = false; }
        Thread t = new Thread(delegate()
        {
            int hata = 0;
            foreach (Satir x in sira)
            {
                Satir s = x; int once = -1;
                Action<int> il = delegate(int y) { if (y == once) return; once = y; Arayuz(delegate { s.Yuzde = y; s.Yaz(Dil.F("k_iniyor", y), Renk.Soluk); s.Invalidate(); }); };
                Action<string> du = delegate(string m) { Arayuz(delegate { s.Yaz(m, Renk.Soluk); }); };
                try
                {
                    if (s == pawn) Is.KurPawn(il, du); else if (s == izin) { du(Dil.T("k_bekle")); Is.IzinVer(); } else if (s == kisayol) Is.Kisayol(); else Is.Kur(s.P, il, du);
                    Arayuz(delegate { Var(s, s == izin ? Dil.T("k_izinok") : s == kisayol ? Dil.T("k_olustu") : Dil.T("k_kuruldu")); });
                }
                catch (Exception e)
                {
                    hata++; System.ComponentModel.Win32Exception w = e as System.ComponentModel.Win32Exception;
                    string m = w != null && w.NativeErrorCode == 1223 ? Dil.T("k_izinyok") : e is WebException ? Dil.T("k_inmedi") : e.Message;
                    Arayuz(delegate { s.Yuzde = -1; s.Yaz(m, Renk.Hata); s.Invalidate(); });
                }
            }
            Arayuz(delegate
            {
                calisiyor = false; kapat.Enabled = dil.Enabled = true;
                foreach (Satir s in hepsi) { s.Kutu.AutoCheck = !s.Hazir; if (s.Goster != null) s.Goster.Enabled = true; }
                Ozetle();
                if (hata > 0) { kur.Text = Dil.T("k_yeniden"); not.Text = Dil.T("k_eksik"); not.ForeColor = Renk.Hata; }
                if (Bitince != null) Bitince();
            });
        });
        t.SetApartmentState(ApartmentState.STA); t.IsBackground = true; t.Start();
    }

    public Action Bitince;
    void Baslat()
    {
        try { ProcessStartInfo i = new ProcessStartInfo(Path.Combine(Is.Kok, "Kadran.exe")); i.UseShellExecute = true; i.WorkingDirectory = Is.Kok; Process.Start(i); Close(); }
        catch (Exception e) { not.Text = e.Message; not.ForeColor = Renk.Hata; }
    }

    [System.Runtime.InteropServices.DllImport("user32.dll")] static extern bool SetProcessDPIAware();
    [System.Runtime.InteropServices.DllImport("user32.dll")] static extern bool ShowWindow(IntPtr w, int n);
    [System.Runtime.InteropServices.DllImport("shell32.dll", CharSet = System.Runtime.InteropServices.CharSet.Unicode)] static extern int SetCurrentProcessExplicitAppUserModelID(string id);
    // Gizli baslatilan bir islemin ilk penceresini Windows da gizleyebilir, bu yuzden ayrica gosterilir
    protected override void OnShown(EventArgs e) { base.OnShown(e); try { ShowWindow(Handle, 5); } catch (Exception) { } Activate(); }
    public static void Ac(string kok)
    {
        Is.Kok = kok; Is.Araclar = Path.Combine(kok, "araclar");
        Dil.Yukle(Path.Combine(kok, "uygulama"), Is.Araclar);
        ServicePointManager.SecurityProtocol = SecurityProtocolType.Tls12;
        try { SetProcessDPIAware(); SetCurrentProcessExplicitAppUserModelID("isibilir.Kadran.Setup"); } catch (Exception) { }
        Application.EnableVisualStyles();
        Point? yer = null;
        while (true)
        {
            KurPencere p = new KurPencere();
            if (yer != null) { p.StartPosition = FormStartPosition.Manual; p.Location = yer.Value; }
            p.FormClosing += delegate { yer = p.Location; };
            Application.Run(p);
            if (!p.Yeniden) return;
        }
    }
}
