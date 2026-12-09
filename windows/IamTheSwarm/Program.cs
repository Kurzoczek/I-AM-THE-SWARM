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
        // uruchomienie automatyczne: logowanie (Run) albo połączenie z siecią (Harmonogram zadań)
        bool auto = args.Contains("--autostart") || args.Contains("--tray");
        bool afterUpdate = args.Contains("--after-update");
        using var mutex = new Mutex(true, MutexName, out bool first);
        if (!first && afterUpdate)
        {
            // poprzednia wersja właśnie się zamyka – czekamy, aż zwolni miejsce
            try { first = mutex.WaitOne(TimeSpan.FromSeconds(30)); } catch (AbandonedMutexException) { first = true; }
        }
        if (afterUpdate)
        {
            var old = (Environment.ProcessPath ?? "") + ".old";
            new Thread(() => { for (int i = 0; i < 20 && File.Exists(old); i++) { try { File.Delete(old); } catch { Thread.Sleep(1000); } } }) { IsBackground = true }.Start();
        }
        if (!first)
        {
            if (auto) return; // aplikacja już działa – nic nie robimy
            // the app is already running – it opens the panel in the browser (with the swarm code, if any)
            try { using var ev = EventWaitHandle.OpenExisting(ShowEventName); ev.Set(); } catch { }
            return;
        }
        RegisterUriScheme();
        ApplicationConfiguration.Initialize();
        TrayApp.EnsureAutostartTask();
        RemoveOldWebViewData();
        using var host = new CoreHost { AutoStart = auto };
        host.Start();
        if (auto)
        {
            // tryb „zapytaj”: czekamy na zgodę (tutaj albo w panelu koordynatora)
            var wake = new WakeForm();
            var ctx = new ApplicationContext();
            wake.Finished += () => ctx.ExitThread();
            Application.Run(ctx); // okno pokaże się samo, jeśli trzeba zapytać
            wake.Dispose();
            if (!wake.Joined)
            {
                host.Stop();
                return;
            }
            host.AutoStart = false; // ewentualny restart rdzenia już bez pytania
        }
        Application.Run(new TrayApp(host, auto || afterUpdate));
        host.Stop();
    }

    /// <summary>The panel used to run in an embedded WebView2 window; its browser data is no longer needed.</summary>
    private static void RemoveOldWebViewData()
    {
        var dir = Path.Combine(CoreHost.AppDir, "WebView2");
        if (!Directory.Exists(dir)) return;
        new Thread(() => { try { Directory.Delete(dir, true); } catch { } }) { IsBackground = true }.Start();
    }
}
