using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Text;

// Pencere metinleri: uygulama/diller.txt. Secilen dil araclar/yerler.txt icinde "dil=xx" olarak durur.
public static class Dil
{
    static readonly Dictionary<string, Dictionary<string, string>> _hepsi = new Dictionary<string, Dictionary<string, string>>();
    public static readonly List<KeyValuePair<string, string>> Adlar = new List<KeyValuePair<string, string>>();
    public static string Kod = "en"; static string _yer;

    public static void Yukle(string uygulama, string araclar)
    {
        _yer = Path.Combine(araclar, "yerler.txt"); _hepsi.Clear(); Adlar.Clear();
        Dictionary<string, string> b = null;
        foreach (string s in File.ReadAllLines(Path.Combine(uygulama, "diller.txt"), Encoding.UTF8))
        {
            if (s.StartsWith("[")) { int j = s.IndexOf(']'); string k = s.Substring(1, j - 1); b = new Dictionary<string, string>(); _hepsi[k] = b; Adlar.Add(new KeyValuePair<string, string>(k, s.Substring(j + 1).Trim())); continue; }
            int i = s.IndexOf('='); if (b != null && i > 0) b[s.Substring(0, i)] = s.Substring(i + 1);
        }
        string sec = CultureInfo.CurrentUICulture.TwoLetterISOLanguageName; // Windows'un dili
        try { foreach (string s in File.ReadAllLines(_yer, Encoding.UTF8)) if (s.StartsWith("dil=", StringComparison.Ordinal)) sec = s.Substring(4).Trim(); } catch (IOException) { }
        Kod = _hepsi.ContainsKey(sec) ? sec : "en";
    }

    public static string T(string k) { string v; return _hepsi.ContainsKey(Kod) && _hepsi[Kod].TryGetValue(k, out v) || _hepsi.ContainsKey("en") && _hepsi["en"].TryGetValue(k, out v) ? v : k; }
    public static string F(string k, object a) { return T(k).Replace("{0}", Convert.ToString(a, CultureInfo.InvariantCulture)); }
    public static string MB(double n) { try { return n.ToString("0.#", new CultureInfo(Kod)) + " MB"; } catch (CultureNotFoundException) { return n.ToString("0.#", CultureInfo.InvariantCulture) + " MB"; } }
}
