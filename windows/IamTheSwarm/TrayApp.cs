using System.Diagnostics;
using System.Reflection;
using Microsoft.Win32;

namespace IamTheSwarm;

/// <summary>
/// The app without its own window: a tray icon with a menu; the swarm panel opens in the default
/// web browser. Closing the browser does not stop the swarm – it keeps running in the background.
/// </summary>
public sealed class TrayApp : ApplicationContext
{
    private readonly CoreHost _host;
    private readonly NotifyIcon _tray = new();
    private readonly Control _ui = new(); // marshals background events to the UI thread
    private readonly System.Windows.Forms.Timer _statusTimer = new() { Interval = 5000 };
    private static readonly HttpClient StatusHttp = new() { Timeout = TimeSpan.FromSeconds(3) };
    private readonly string _panel = $"http://127.0.0.1:{CoreHost.Port}/";
    private const string RunKey = @"Software\Microsoft\Windows\CurrentVersion\Run";
    /// <summary>Uninstall entry written by the installer (Inno Setup AppId + "_is1").</summary>
    private const string UninstallKey = @"Software\Microsoft\Windows\CurrentVersion\Uninstall\{8F44FC78-C738-4ED3-A0D9-93842C49C7A6}_is1";
    private const int PanelWaitSteps = 120;           // × 500 ms = up to 60 s for the core to start
    private const int BalloonMs = 6000;
    private string _statusSince = "";
    private string _askedTag = "";
    private bool _versionNoted;
    private bool _exiting;

    public TrayApp(CoreHost host, bool startHidden)
    {
        _host = host;
        _ = _ui.Handle; // create the window handle so BeginInvoke works
        BuildTray();
        ListenForShowRequests();
        _host.QuitRequested += () => OnUi(ExitApp);
        _host.UpdateReady += () => OnUi(ApplyUpdate);
        // started by the user: open the panel as soon as the core answers;
        // started automatically (logon, network, after an update): only the tray icon
        if (!startHidden || File.Exists(Program.PendingJoinPath)) _ = OpenPanelWhenReady("");
    }

    private void OnUi(Action a)
    {
        try { _ui.BeginInvoke(a); } catch { }
    }

    private void BuildTray()
    {
        using (var s = Assembly.GetExecutingAssembly().GetManifestResourceStream("app.ico"))
            _tray.Icon = s != null ? new Icon(s) : SystemIcons.Application;
        _tray.Text = "I am THE SWARM";
        var menu = new ContextMenuStrip();
        var open = menu.Items.Add("Otwórz panel w przeglądarce", null, (_, _) => _ = OpenPanelWhenReady(""));
        open.Font = new Font(open.Font, FontStyle.Bold);
        var auto = new ToolStripMenuItem("Uruchamiaj samo (logowanie, połączenie z siecią)") { Checked = IsAutostart(), CheckOnClick = true };
        auto.CheckedChanged += (_, _) => SetAutostart(auto.Checked);
        menu.Items.Add(auto);
        menu.Items.Add("Dziennik rdzenia", null, (_, _) => { if (File.Exists(CoreHost.LogPath)) OpenExternal(CoreHost.LogPath); });
        menu.Items.Add("Folder aplikacji", null, (_, _) => OpenExternal(CoreHost.AppDir));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add("⬆ Aktualizuj ten komputer", null, (_, _) => _ = OpenPanelWhenReady("update=self"));
        menu.Items.Add("⬆ Aktualizuj cały rój (po kolei)", null, (_, _) => _ = OpenPanelWhenReady("update=all"));
        menu.Items.Add("Odłącz od roju…", null, (_, _) => _ = OpenPanelWhenReady("leave"));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add("Zakończ (zapyta ponownie po połączeniu z siecią)", null, (_, _) => ExitApp());
        menu.Items.Add("Wyłącz udział w roju (do ręcznego uruchomienia)", null, (_, _) => { SetAutostart(false); ExitApp(); });
        _tray.ContextMenuStrip = menu;
        _tray.DoubleClick += (_, _) => _ = OpenPanelWhenReady("");
        _tray.BalloonTipClicked += (_, _) => _ = OpenPanelWhenReady("");
        _tray.Visible = true;
        _statusTimer.Tick += async (_, _) => await PollStatus();
        _statusTimer.Start();
    }

    /// <summary>Another start of the app (Start menu, swarm link) asks this instance to open the panel.</summary>
    private void ListenForShowRequests()
    {
        var ev = new EventWaitHandle(false, EventResetMode.AutoReset, Program.ShowEventName);
        new Thread(() =>
        {
            while (true)
            {
                ev.WaitOne();
                OnUi(() => _ = OpenPanelWhenReady(""));
            }
        }) { IsBackground = true }.Start();
    }

    /// <summary>
    /// Opens the panel in the default browser once the core answers. A swarm code passed by a
    /// link (iamtheswarm://join…) goes to the join wizard; otherwise <paramref name="action"/>
    /// (e.g. "update=self") is passed to the panel after #.
    /// </summary>
    private async Task OpenPanelWhenReady(string action)
    {
        await WaitForCore();
        var hash = action.Length > 0 ? "#" + action + "&t=" + DateTime.Now.Ticks : "";
        var join = TakePendingJoin();
        if (join.Length > 0) hash = "#join=" + Uri.EscapeDataString(join);
        OpenExternal(_panel + hash);
    }

    private async Task WaitForCore()
    {
        for (int i = 0; i < PanelWaitSteps; i++)
        {
            try
            {
                using var r = await StatusHttp.GetAsync(_panel + "api/hello");
                if (r.IsSuccessStatusCode) return;
            }
            catch { }
            await Task.Delay(500);
        }
    }

    private static string TakePendingJoin()
    {
        try
        {
            if (!File.Exists(Program.PendingJoinPath)) return "";
            var code = File.ReadAllText(Program.PendingJoinPath).Trim();
            File.Delete(Program.PendingJoinPath);
            return code;
        }
        catch { return ""; }
    }

    /// <summary>
    /// Swarm state on the tray icon: tooltip and balloons about important events (new device,
    /// join request, update, finished job…).
    /// </summary>
    private async Task PollStatus()
    {
        try
        {
            var url = _panel + "api/local/status" + (_statusSince.Length > 0 ? "?since=" + Uri.EscapeDataString(_statusSince) : "");
            using var doc = System.Text.Json.JsonDocument.Parse(await StatusHttp.GetStringAsync(url));
            var r = doc.RootElement;
            var tip = r.TryGetProperty("tooltip", out var t) ? t.GetString() ?? "" : r.GetProperty("line").GetString() ?? "";
            _tray.Text = tip.Length > 127 ? tip[..126] + "…" : tip; // Windows limit
            NoteInstalledVersion(r);
            var first = _statusSince.Length == 0;
            if (r.TryGetProperty("now", out var now)) _statusSince = now.GetString() ?? "";
            if (r.TryGetProperty("askUpdate", out var ask) && ask.ValueKind == System.Text.Json.JsonValueKind.Object)
                AskUpdate(ask.GetProperty("tag").GetString() ?? "");
            if (first || !r.TryGetProperty("events", out var evs) || evs.ValueKind != System.Text.Json.JsonValueKind.Array) return;
            var list = evs.EnumerateArray().ToList();
            if (list.Count == 0) return;
            var last = list[^1];
            var title = last.GetProperty("title").GetString() ?? "I am THE SWARM";
            var text = last.GetProperty("text").GetString() ?? "";
            if (list.Count > 1) text += $"\n(+{list.Count - 1} innych zdarzeń)";
            var icon = (last.GetProperty("level").GetString() ?? "") switch { "error" => ToolTipIcon.Error, "warn" => ToolTipIcon.Warning, _ => ToolTipIcon.Info };
            _tray.ShowBalloonTip(BalloonMs, title, text, icon);
        }
        catch
        {
            _tray.Text = "I am THE SWARM – uruchamianie…";
        }
    }

    /// <summary>
    /// The app updates itself without the installer – keep the version shown in
    /// Settings → Apps up to date (only when it was installed with the installer).
    /// </summary>
    private void NoteInstalledVersion(System.Text.Json.JsonElement status)
    {
        if (_versionNoted) return;
        _versionNoted = true;
        try
        {
            var v = status.GetProperty("version").GetString() ?? "";
            var b = status.TryGetProperty("build", out var bb) ? bb.ToString() : "";
            using var k = Registry.CurrentUser.OpenSubKey(UninstallKey, writable: true);
            if (k == null || v.Length == 0) return;
            k.SetValue("DisplayVersion", b.Length > 0 && b != "0" && b != "dev" ? $"{v} (build {b})" : v);
        }
        catch { }
    }

    /// <summary>„Zapytaj o instalację”: a dialog about a new version (once per version in this session).</summary>
    private void AskUpdate(string tag)
    {
        if (tag.Length == 0 || tag == _askedTag) return;
        _askedTag = tag;
        OnUi(async () =>
        {
            var install = new TaskDialogButton("Zainstaluj");
            var later = new TaskDialogButton("Później");
            var skip = new TaskDialogButton("Pomiń tę wersję");
            var page = new TaskDialogPage
            {
                Caption = "I am THE SWARM",
                Heading = "Dostępna nowa wersja " + tag,
                Text = "Zainstalować aktualizację na tym komputerze?\nBieżące zadania zostaną najpierw dokończone. Ustawienia: panel → Urządzenia → Aktualizacje.",
                Icon = TaskDialogIcon.Information,
                Buttons = { install, later, skip },
                DefaultButton = install,
            };
            var res = TaskDialog.ShowDialog(page);
            var action = res == install ? "install" : res == skip ? "skip" : "later";
            try
            {
                using var body = new StringContent("{\"action\":\"" + action + "\"}", System.Text.Encoding.UTF8, "application/json");
                await StatusHttp.PostAsync(_panel + "api/local/update", body);
            }
            catch { }
        });
    }

    private void ExitApp()
    {
        if (_exiting) return;
        _exiting = true;
        _tray.Visible = false;
        _host.Stop();
        ExitThread();
    }

    private static void OpenExternal(string target)
    {
        try { Process.Start(new ProcessStartInfo(target) { UseShellExecute = true }); } catch { }
    }

    /// <summary>
    /// Update: unpack the release ZIP, replace the files next to the exe (a running exe can be
    /// renamed), start the new version and close this one. On error – back to work.
    /// </summary>
    private void ApplyUpdate()
    {
        string? renamed = null;
        var exe = Environment.ProcessPath ?? "";
        try
        {
            var ready = Path.Combine(CoreHost.UpdateDir, "ready.json");
            using var doc = System.Text.Json.JsonDocument.Parse(File.ReadAllText(ready));
            var zip = doc.RootElement.GetProperty("file").GetString() ?? "";
            var tag = doc.RootElement.TryGetProperty("tag", out var t) ? t.GetString() : "";
            File.Delete(ready);
            var staging = Path.Combine(CoreHost.UpdateDir, "new");
            if (Directory.Exists(staging)) Directory.Delete(staging, true);
            System.IO.Compression.ZipFile.ExtractToDirectory(zip, staging);
            var target = AppContext.BaseDirectory;
            renamed = exe + ".old";
            if (File.Exists(renamed)) File.Delete(renamed);
            File.Move(exe, renamed); // a running file can be renamed
            foreach (var src in Directory.GetFiles(staging, "*", SearchOption.AllDirectories))
            {
                var dst = Path.Combine(target, Path.GetRelativePath(staging, src));
                Directory.CreateDirectory(Path.GetDirectoryName(dst)!);
                File.Copy(src, dst, overwrite: true);
            }
            Directory.Delete(staging, true);
            try { File.Delete(zip); } catch { }
            _tray.ShowBalloonTip(3000, "I am THE SWARM", $"Zainstalowano {tag} – uruchamianie nowej wersji…", ToolTipIcon.Info);
            Process.Start(new ProcessStartInfo(exe, "--after-update") { UseShellExecute = false });
            _exiting = true;
            _tray.Visible = false;
            ExitThread();
        }
        catch (Exception ex)
        {
            try { if (renamed != null && File.Exists(renamed) && !File.Exists(exe)) File.Move(renamed, exe); } catch { }
            _tray.ShowBalloonTip(5000, "I am THE SWARM", "Aktualizacja nieudana: " + ex.Message, ToolTipIcon.Warning);
            _host.Start(); // back to work on the current version
        }
    }

    private static bool IsAutostart()
    {
        using var k = Registry.CurrentUser.OpenSubKey(RunKey);
        return k?.GetValue("IamTheSwarm") != null;
    }

    private static void SetAutostart(bool on)
    {
        using var k = Registry.CurrentUser.CreateSubKey(RunKey);
        if (on) k.SetValue("IamTheSwarm", $"\"{Environment.ProcessPath}\" --autostart");
        else k.DeleteValue("IamTheSwarm", false);
        SetNetworkTask(on);
    }

    internal const string TaskName = "IamTheSwarm-po-polaczeniu-z-siecia";

    /// <summary>At start: when autostart is on, make sure the "after connecting to a network" task exists too.</summary>
    public static void EnsureAutostartTask()
    {
        try
        {
            if (!IsAutostart()) return;
            using (var k = Registry.CurrentUser.CreateSubKey(RunKey))
                k.SetValue("IamTheSwarm", $"\"{Environment.ProcessPath}\" --autostart");
            var marker = Path.Combine(CoreHost.AppDir, "network-task.txt");
            if (File.Exists(marker) && File.ReadAllText(marker) == Environment.ProcessPath) return;
            if (SetNetworkTask(true)) File.WriteAllText(marker, Environment.ProcessPath ?? "");
        }
        catch { }
    }

    /// <summary>Task Scheduler: after connecting to a network (NetworkProfile event 10000) start the app with --autostart.</summary>
    private static bool SetNetworkTask(bool on)
    {
        try
        {
            if (!on)
            {
                RunSchtasks($"/Delete /TN \"{TaskName}\" /F");
                try { File.Delete(Path.Combine(CoreHost.AppDir, "network-task.txt")); } catch { }
                return true;
            }
            var user = System.Security.Principal.WindowsIdentity.GetCurrent().Name;
            var exe = Environment.ProcessPath ?? "";
            string esc(string s) => System.Security.SecurityElement.Escape(s) ?? "";
            var query = "<QueryList><Query Id=\"0\" Path=\"Microsoft-Windows-NetworkProfile/Operational\"><Select Path=\"Microsoft-Windows-NetworkProfile/Operational\">*[System[(EventID=10000)]]</Select></Query></QueryList>";
            var xml = $@"<?xml version=""1.0"" encoding=""UTF-16""?>
<Task version=""1.2"" xmlns=""http://schemas.microsoft.com/windows/2004/02/mit/task"">
  <RegistrationInfo><Description>I am THE SWARM: po połączeniu z siecią zapytaj o dołączenie do roju</Description></RegistrationInfo>
  <Triggers>
    <EventTrigger><Enabled>true</Enabled><Delay>PT10S</Delay><Subscription>{esc(query)}</Subscription></EventTrigger>
  </Triggers>
  <Principals><Principal id=""Author""><UserId>{esc(user)}</UserId><LogonType>InteractiveToken</LogonType><RunLevel>LeastPrivilege</RunLevel></Principal></Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context=""Author""><Exec><Command>{esc(exe)}</Command><Arguments>--autostart</Arguments></Exec></Actions>
</Task>";
            var file = Path.Combine(CoreHost.AppDir, "network-task.xml");
            File.WriteAllText(file, xml, System.Text.Encoding.Unicode);
            return RunSchtasks($"/Create /TN \"{TaskName}\" /XML \"{file}\" /F") == 0;
        }
        catch { return false; }
    }

    private static int RunSchtasks(string args)
    {
        using var p = Process.Start(new ProcessStartInfo("schtasks.exe", args) { CreateNoWindow = true, UseShellExecute = false });
        if (p == null) return -1;
        p.WaitForExit(15000);
        return p.HasExited ? p.ExitCode : -1;
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing)
        {
            _tray.Dispose();
            _statusTimer.Dispose();
            _ui.Dispose();
        }
        base.Dispose(disposing);
    }
}
