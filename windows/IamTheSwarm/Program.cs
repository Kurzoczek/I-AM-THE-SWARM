namespace IamTheSwarm;

internal static class Program
{
    private const string MutexName = "Local\\IamTheSwarm.SingleInstance";
    internal const string ShowEventName = "Local\\IamTheSwarm.Show";

    [STAThread]
    private static void Main(string[] args)
    {
        using var mutex = new Mutex(true, MutexName, out bool first);
        if (!first)
        {
            // aplikacja już działa – pokaż jej okno
            try { using var ev = EventWaitHandle.OpenExisting(ShowEventName); ev.Set(); } catch { }
            return;
        }
        ApplicationConfiguration.Initialize();
        bool startHidden = args.Contains("--tray");
        using var host = new CoreHost();
        host.Start();
        Application.Run(new MainForm(host, startHidden));
        host.Stop();
    }
}
