using System.Diagnostics;
using System.Reflection;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;
using Microsoft.Win32;

namespace IamTheSwarm;

/// <summary>
/// Okno aplikacji: panel roju w WebView2 + ikona w zasobniku.
/// Zamknięcie okna chowa je do zasobnika – rój działa dalej.
/// </summary>
public sealed class MainForm : Form
{
    private readonly CoreHost _host;
    private readonly WebView2 _web = new() { Dock = DockStyle.Fill };
    private readonly Label _splash = new()
    {
        Dock = DockStyle.Fill,
        Text = "I am THE SWARM\n\nUruchamianie roju…",
        TextAlign = ContentAlignment.MiddleCenter,
        ForeColor = Color.FromArgb(217, 200, 240),
        BackColor = Color.FromArgb(11, 7, 16),
        Font = new Font("Segoe UI", 16f),
    };
    private readonly NotifyIcon _tray = new();
    private readonly System.Windows.Forms.Timer _statusTimer = new() { Interval = 5000 };
    private static readonly System.Net.Http.HttpClient StatusHttp = new() { Timeout = TimeSpan.FromSeconds(3) };
    private string _statusSince = "";

    /// <summary>
    /// Stan roju na ikonie w zasobniku: podpowiedź po najechaniu kursorem i dymki o ważnych
    /// zdarzeniach (nowe urządzenie, prośba o dołączenie, aktualizacja, gotowe zadanie…).
    /// </summary>
    private async Task PollStatus()
    {
        try
        {
            var url = $"http://127.0.0.1:{CoreHost.Port}/api/local/status" + (_statusSince.Length > 0 ? "?since=" + Uri.EscapeDataString(_statusSince) : "");
            using var doc = System.Text.Json.JsonDocument.Parse(await StatusHttp.GetStringAsync(url));
            var r = doc.RootElement;
            var tip = r.TryGetProperty("tooltip", out var t) ? t.GetString() ?? "" : r.GetProperty("line").GetString() ?? "";
            _tray.Text = tip.Length > 127 ? tip[..126] + "…" : tip; // limit Windows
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
            _tray.ShowBalloonTip(6000, title, text, icon);
        }
        catch
        {
            _tray.Text = "I am THE SWARM – uruchamianie…";
        }
    }
    private string _askedTag = "";

    /// <summary>„Zapytaj o instalację”: okno z pytaniem o nową wersję (raz na wersję w tej sesji).</summary>
    private void AskUpdate(string tag)
    {
        if (tag.Length == 0 || tag == _askedTag) return;
        _askedTag = tag;
        BeginInvoke(new Action(async () =>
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
            var res = TaskDialog.ShowDialog(this, page);
            var action = res == install ? "install" : res == skip ? "skip" : "later";
            try
            {
                using var body = new StringContent("{\"action\":\"" + action + "\"}", System.Text.Encoding.UTF8, "application/json");
                await StatusHttp.PostAsync($"http://127.0.0.1:{CoreHost.Port}/api/local/update", body);
            }
            catch { }
        }));
    }

    private bool _exiting;
    private bool _hintShown;
    private readonly bool _startHidden;
    private readonly string _panel = $"http://127.0.0.1:{CoreHost.Port}/";
    private const string RunKey = @"Software\Microsoft\Windows\CurrentVersion\Run";

    public MainForm(CoreHost host, bool startHidden)
    {
        _host = host;
        _startHidden = startHidden;
        Text = "I am THE SWARM";
        Width = 1280;
        Height = 860;
        StartPosition = FormStartPosition.CenterScreen;
        BackColor = Color.FromArgb(11, 7, 16);
        using (var s = Assembly.GetExecutingAssembly().GetManifestResourceStream("app.ico"))
            if (s != null) Icon = new Icon(s);

        Controls.Add(_web);
        Controls.Add(_splash);
        _splash.BringToFront();

        BuildTray();
        ListenForShowRequests();
        _host.QuitRequested += () => { try { BeginInvoke(new Action(ExitApp)); } catch { } };
        _host.UpdateReady += () => { try { BeginInvoke(new Action(ApplyUpdate)); } catch { } };
        Load += async (_, _) => await InitAsync();
        FormClosing += OnFormClosing;
        Shown += (_, _) => { if (_startHidden) Hide(); };
    }

    private void BuildTray()
    {
        _tray.Icon = Icon;
        _tray.Text = "I am THE SWARM";
        var menu = new ContextMenuStrip();
        menu.Items.Add("Otwórz panel", null, (_, _) => ShowWindow());
        menu.Items.Add("Otwórz w przeglądarce", null, (_, _) => OpenExternal(_panel));
        var auto = new ToolStripMenuItem("Uruchamiaj samo (logowanie, połączenie z siecią)") { Checked = IsAutostart(), CheckOnClick = true };
        auto.CheckedChanged += (_, _) => SetAutostart(auto.Checked);
        menu.Items.Add(auto);
        menu.Items.Add("Dziennik rdzenia", null, (_, _) =>
        {
            if (File.Exists(CoreHost.LogPath)) OpenExternal(CoreHost.LogPath);
        });
        menu.Items.Add("Folder aplikacji", null, (_, _) => OpenExternal(CoreHost.AppDir));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add("⬆ Aktualizuj ten komputer", null, (_, _) => PanelAction("update=self"));
        menu.Items.Add("⬆ Aktualizuj cały rój (po kolei)", null, (_, _) => PanelAction("update=all"));
        menu.Items.Add("Odłącz od roju…", null, (_, _) => PanelAction("leave"));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add("Zakończ (zapyta ponownie po połączeniu z siecią)", null, (_, _) => ExitApp());
        menu.Items.Add("Wyłącz udział w roju (do ręcznego uruchomienia)", null, (_, _) => { SetAutostart(false); ExitApp(); });
        _tray.ContextMenuStrip = menu;
        _tray.DoubleClick += (_, _) => ShowWindow();
        _tray.BalloonTipClicked += (_, _) => ShowWindow();
        _tray.Visible = true;
        _statusTimer.Tick += async (_, _) => await PollStatus();
        _statusTimer.Start();
    }

    private void ListenForShowRequests()
    {
        var ev = new EventWaitHandle(false, EventResetMode.AutoReset, Program.ShowEventName);
        var t = new Thread(() =>
        {
            while (true)
            {
                ev.WaitOne();
                try { BeginInvoke(new Action(ShowWindow)); } catch { }
            }
        }) { IsBackground = true };
        t.Start();
    }

    private async Task InitAsync()
    {
        try
        {
            var env = await CoreWebView2Environment.CreateAsync(null, Path.Combine(CoreHost.AppDir, "WebView2"));
            await _web.EnsureCoreWebView2Async(env);
        }
        catch (Exception ex)
        {
            _splash.Text = "Brak środowiska Microsoft Edge WebView2.\nZainstaluj „WebView2 Runtime” ze strony Microsoft\nalbo użyj menu w zasobniku → Otwórz w przeglądarce.\n\n" + ex.Message;
            return;
        }
        var core = _web.CoreWebView2;
        core.Settings.IsStatusBarEnabled = false;
        core.Settings.AreDevToolsEnabled = true;
        // linki zewnętrzne (np. Hugging Face) – w domyślnej przeglądarce
        core.NewWindowRequested += (_, e) => { e.Handled = true; OpenExternal(e.Uri); };
        core.NavigationStarting += (_, e) =>
        {
            if (Uri.TryCreate(e.Uri, UriKind.Absolute, out var u) && u.Host != "127.0.0.1" && u.Host != "localhost")
            {
                e.Cancel = true;
                OpenExternal(e.Uri);
            }
        };

        using var http = new HttpClient { Timeout = TimeSpan.FromSeconds(2) };
        for (int i = 0; i < 120; i++)
        {
            try
            {
                var r = await http.GetAsync(_panel + "api/hello");
                if (r.IsSuccessStatusCode) break;
            }
            catch { }
            await Task.Delay(500);
        }
        _web.Source = new Uri(_panel);
        _splash.Visible = false;
        TryPendingJoin();
    }

    /// <summary>Działanie wykonywane przez panel (po zalogowaniu): aktualizacja, odłączenie od roju.</summary>
    private void PanelAction(string action)
    {
        ShowWindow();
        try { _web.Source = new Uri(_panel + "#" + action + "&t=" + DateTime.Now.Ticks); } catch { }
    }

    /// <summary>Kod roju przekazany z linku – kreator dołączy automatycznie.</summary>
    private void TryPendingJoin()
    {
        try
        {
            if (!File.Exists(Program.PendingJoinPath) || _web.CoreWebView2 == null) return;
            var code = File.ReadAllText(Program.PendingJoinPath).Trim();
            File.Delete(Program.PendingJoinPath);
            if (code.Length > 0) _web.Source = new Uri(_panel + "#join=" + Uri.EscapeDataString(code));
        }
        catch { }
    }

    private void OnFormClosing(object? sender, FormClosingEventArgs e)
    {
        if (_exiting || e.CloseReason == CloseReason.WindowsShutDown) return;
        e.Cancel = true;
        Hide();
        if (!_hintShown)
        {
            _hintShown = true;
            _tray.ShowBalloonTip(4000, "I am THE SWARM", "Rój działa dalej w tle. Ikona jest w zasobniku obok zegara.", ToolTipIcon.Info);
        }
    }

    private void ShowWindow()
    {
        TryPendingJoin();
        Show();
        if (WindowState == FormWindowState.Minimized) WindowState = FormWindowState.Normal;
        Activate();
    }

    private void ExitApp()
    {
        _exiting = true;
        _tray.Visible = false;
        _host.Stop();
        Application.Exit();
    }

    private static void OpenExternal(string target)
    {
        try { Process.Start(new ProcessStartInfo(target) { UseShellExecute = true }); } catch { }
    }

    /// <summary>
    /// Aktualizacja: rozpakowanie ZIP z wydania, podmiana plików obok exe (działający exe da się
    /// przemianować), uruchomienie nowej wersji i zamknięcie tej. Przy błędzie – powrót do pracy.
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
            File.Move(exe, renamed); // działający plik można przemianować
            foreach (var src in Directory.GetFiles(staging, "*", SearchOption.AllDirectories))
            {
                var rel = Path.GetRelativePath(staging, src);
                var dst = Path.Combine(target, rel);
                Directory.CreateDirectory(Path.GetDirectoryName(dst)!);
                File.Copy(src, dst, overwrite: true);
            }
            Directory.Delete(staging, true);
            try { File.Delete(zip); } catch { }
            _tray.ShowBalloonTip(3000, "I am THE SWARM", $"Zainstalowano {tag} – uruchamianie nowej wersji…", ToolTipIcon.Info);
            Process.Start(new ProcessStartInfo(exe, "--after-update") { UseShellExecute = false });
            _exiting = true;
            _tray.Visible = false;
            Application.Exit();
        }
        catch (Exception ex)
        {
            try { if (renamed != null && File.Exists(renamed) && !File.Exists(exe)) File.Move(renamed, exe); } catch { }
            _tray.ShowBalloonTip(5000, "I am THE SWARM", "Aktualizacja nieudana: " + ex.Message, ToolTipIcon.Warning);
            _host.Start(); // wracamy do pracy na obecnej wersji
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

    private const string TaskName = "IamTheSwarm-po-polaczeniu-z-siecia";

    /// <summary>Przy starcie: jeśli autostart jest włączony, upewnij się, że jest też zadanie „po połączeniu z siecią”.</summary>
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

    /// <summary>Harmonogram zadań: po połączeniu z siecią (zdarzenie NetworkProfile 10000) uruchom aplikację z --autostart.</summary>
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
        if (disposing) _tray.Dispose();
        base.Dispose(disposing);
    }
}
