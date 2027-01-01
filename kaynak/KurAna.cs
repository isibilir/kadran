using System;
using System.Windows.Forms;

// Kadran-Setup.exe
static class KurAna
{
    [STAThread]
    static void Main()
    {
        try { KurPencere.Ac(AppDomain.CurrentDomain.BaseDirectory.TrimEnd((char)92, '/')); }
        catch (Exception e) { MessageBox.Show(e.Message, "Kadran"); }
    }
}
