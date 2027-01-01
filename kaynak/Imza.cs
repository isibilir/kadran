using System;
using System.Diagnostics;
using System.Drawing;
using System.Windows.Forms;

// Iki pencerenin altindaki surum numarasi (Surum*.cs), yapimci ve gizlilik baglantilari
static class Imza
{
    public static void Ekle(Form f, int x, int ust, int genis)
    {
        LinkLabel l = new LinkLabel(); string y = "Kadran " + System.Reflection.Assembly.GetExecutingAssembly().GetName().Version.ToString(3) + "     " + Dil.T("w_yapan") + "     ", g = Dil.T("w_gizlilik"); int i = y.IndexOf("isibilir.io", StringComparison.Ordinal);
        l.Text = y + g; l.Links.Clear();
        if (i >= 0) l.Links.Add(i, 11, "https://isibilir.io/");
        l.Links.Add(y.Length, g.Length, "https://isibilir.io/privacy/");
        l.LinkColor = l.ActiveLinkColor = l.VisitedLinkColor = Color.FromArgb(75, 205, 170); l.LinkBehavior = LinkBehavior.HoverUnderline; l.ForeColor = Color.FromArgb(170, 181, 177);
        l.LinkClicked += delegate(object o, LinkLabelLinkClickedEventArgs e) { Git((string)e.Link.LinkData); };
        l.SetBounds(x, ust, genis, 24); f.Controls.Add(l);
    }

    // explorer uzerinden acilir, tarayici yonetici izniyle calismasin
    public static void Git(string adres) { try { Process.Start("explorer.exe", "\"" + adres + "\""); } catch (Exception) { } }
}
