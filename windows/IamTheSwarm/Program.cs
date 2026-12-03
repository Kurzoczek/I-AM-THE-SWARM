namespace IamTheSwarm;

internal static class Program
{
    private const string MutexName = "Local\\IamTheSwarm.SingleInstance";
    internal const string ShowEventName = "Local\\IamTheSwarm.Show";
    internal static string PendingJoinPath => Path.Combine(CoreHost.AppDir, "pending-join.txt");

    /// <summary>Linki iamtheswarm://join?... (kod QR roju) otwierają tę aplikację.</summary>
    private static void RegisterUriScheme()
    {
        try
        {
            using var k = Microsoft.Win32.Registry.CurrentUser.CreateSubKey(@"Software\Classes\iamtheswarm");
            k.SetValue("", "URL:I am THE SWARM");
            k.SetValue("URL Protocol", "");
            using var cmd = k.CreateSubKey(@"shell\open\command");
            cmd.SetValue("", $"\"{Environment.ProcessPath}\" \"%1\"");
        }
        catch { }
    }

    [STAThread]
    private static void Main(string[] args)
    {
        // kod roju z linku / QR: iamtheswarm://join?...
        var join = args.FirstOrDefault(a => a.StartsWith("iamtheswarm://", StringComparison.OrdinalIgnoreCase));
        if (join != null)
        {
            Directory.CreateDirectory(CoreHost.AppDir);
            File.WriteAllText(PendingJoinPath, join);
        }
        using var mutex = new Mutex(true, MutexName, out bool first);
        if (!first)
        {
            // aplikacja już działa – pokaż jej okno (i przekaż kod roju)
            try { using var ev = EventWaitHandle.OpenExisting(ShowEventName); ev.Set(); } catch { }
            return;
        }
        RegisterUriScheme();
        ApplicationConfiguration.Initialize();
        bool startHidden = args.Contains("--tray");
        using var host = new CoreHost();
        host.Start();
        Application.Run(new MainForm(host, startHidden));
        host.Stop();
    }
}
