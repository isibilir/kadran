using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Net;
using System.Text;
using System.Threading;
using System.Windows.Forms;
using System.Xml;

// Kadran.exe: LibreHardwareMonitor'u ve PresentMon'u baslatir, paneli aga acar, kapaninca ikisini de kapatir.
// LibreHardwareMonitor'un fan ayari gibi yazma adreslerini iletmez. Agdan yalnizca panelin gorunum ayarlari kaydedilebilir.
static class Basla
{
    const int Port = 8090;

    [STAThread]
    static void Main()
    {
        try
        {
            string kok = AppDomain.CurrentDomain.BaseDirectory.TrimEnd((char)92, '/');
            KadranPencere.Hazirla();
            Dil.Yukle(Path.Combine(kok, "uygulama"), Path.Combine(kok, "araclar"));
            Calis(kok);
        }
        catch (Exception e) { MessageBox.Show(e.Message, "Kadran"); }
    }

    static void Calis(string kok)
    {
        string araclar = Path.Combine(kok, "araclar"), uygulama = Path.Combine(kok, "uygulama"), panel = Path.Combine(uygulama, "panel.html");
        if (!KadranPencere.IlkMi()) return;
        Directory.CreateDirectory(araclar);
        if (!File.Exists(panel)) throw new FileNotFoundException(Dil.T("w_panelyok"));
        // Hizli yeniden baslatmada port birkac saniye dolu kalabilir
        for (int i = 0; i < 6 && KadranSunucu.Port == 0; i++) { try { KadranSunucu.Listen(Port); } catch (Exception) { Thread.Sleep(700); } }
        if (KadranSunucu.Port == 0) throw new InvalidOperationException(Dil.F("w_port", Port));

        string kaynak = "http://127.0.0.1:8085/data.json", secilen = Yer(araclar, "LibreHardwareMonitor");
        string lhm = secilen ?? Path.Combine(Path.Combine(araclar, "LibreHardwareMonitor"), "LibreHardwareMonitor.exe");
        List<string> mesaj = new List<string>();
        if (Ulasilir(kaynak)) mesaj.Add(Dil.T("w_zaten"));
        else if (Process.GetProcessesByName("LibreHardwareMonitor").Length > 0) throw new InvalidOperationException(Dil.T("w_ulas"));
        else if (File.Exists(lhm))
        {
            kaynak = LhmAyar(Path.ChangeExtension(lhm, ".config"), secilen != null);
            ProcessStartInfo i = new ProcessStartInfo(lhm); i.WorkingDirectory = Path.GetDirectoryName(lhm); i.WindowStyle = ProcessWindowStyle.Minimized; i.UseShellExecute = true;
            KadranSunucu.CloseWithMe(Process.Start(i));
            mesaj.Add(Dil.T("w_lhm"));
        }
        else
        {
            if (KadranPencere.Sor(Dil.T("w_lhmyok"))) { ProcessStartInfo i = new ProcessStartInfo(Path.Combine(kok, "Kadran-Setup.exe")); i.WorkingDirectory = kok; i.UseShellExecute = true; Process.Start(i); }
            return;
        }

        string pm = Yer(araclar, "PresentMon");
        if (pm == null) { string[] l = Directory.GetFiles(araclar, "PresentMon*.exe"); Array.Sort(l); if (l.Length > 0) pm = l[l.Length - 1]; }
        if (pm != null) KadranSunucu.StartPresentMon(pm);
        mesaj.Add(Dil.T(pm != null ? "w_pm" : "w_pmyok"));

        KadranSunucu.Start(panel, kaynak, Path.Combine(araclar, "ayarlar.json"));
        KadranPencere.Calistir(Path.Combine(uygulama, "kadran.ico"), string.Join("\r\n", mesaj.ToArray()));
    }

    // Kurulumda gosterilen yer (araclar/yerler.txt), yoksa null: Kadran'in kendi indirdigi kullanilir
    public static string Yer(string araclar, string ad)
    {
        string f = Path.Combine(araclar, "yerler.txt");
        if (File.Exists(f))
            foreach (string s in File.ReadAllLines(f, Encoding.UTF8))
                if (s.StartsWith(ad + "=", StringComparison.Ordinal)) { string y = s.Substring(ad.Length + 1).Trim(); if (File.Exists(y)) return y; }
        return null;
    }

    static bool Ulasilir(string adres)
    {
        try { WebRequest r = WebRequest.Create(adres); r.Proxy = null; r.Timeout = 2000; r.GetResponse().Close(); return true; } catch (Exception) { return false; }
    }

    // LibreHardwareMonitor'un ayar dosyasinda web sunucusunu acar ve veri adresini dondurur.
    // Kadran'in kendi kopyasinda sunucu yalnizca bu bilgisayara (127.0.0.1) acilir, tablete veriyi Kadran iletir.
    // Kullanicinin kendi kopyasinda (onun) var olan adres, port ve parola ayarlarina dokunulmaz.
    public static string LhmAyar(string dosya, bool onun)
    {
        XmlDocument x = new XmlDocument(); XmlNode a = null;
        if (File.Exists(dosya))
        {
            try { x.Load(dosya); a = x.SelectSingleNode("/configuration/appSettings"); }
            catch (Exception) { if (onun) throw new InvalidDataException(Dil.F("w_ayar", dosya)); }
        }
        if (a == null) { x = new XmlDocument(); x.LoadXml("<configuration><appSettings/></configuration>"); a = x.SelectSingleNode("/configuration/appSettings"); }
        string[,] ayar = { { "runWebServerMenuItem", "true" }, { "listenerIp", "127.0.0.1" }, { "listenerPort", "8085" }, { "authenticationEnabled", "false" },
            { "startMinMenuItem", "true" }, { "minTrayMenuItem", "true" }, { "minCloseMenuItem", "false" } };
        Dictionary<string, string> son = new Dictionary<string, string>();
        for (int i = 0; i < ayar.GetLength(0); i++)
        {
            string k = ayar[i, 0]; XmlElement n = (XmlElement)a.SelectSingleNode("add[@key='" + k + "']");
            if (n != null && onun && k != "runWebServerMenuItem") { son[k] = n.GetAttribute("value"); continue; }
            if (n == null) { n = x.CreateElement("add"); n.SetAttribute("key", k); a.AppendChild(n); }
            n.SetAttribute("value", ayar[i, 1]); son[k] = ayar[i, 1];
        }
        x.Save(dosya);
        if (son["authenticationEnabled"] == "true") throw new InvalidOperationException(Dil.T("w_parola"));
        IPAddress ip; string konak = IPAddress.TryParse(son["listenerIp"], out ip) && !ip.Equals(IPAddress.Any) ? son["listenerIp"] : "127.0.0.1";
        return "http://" + konak + ":" + son["listenerPort"] + "/data.json";
    }
}
