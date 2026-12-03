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
        var auto = new ToolStripMenuItem("Uruchamiaj z Windows") { Checked = IsAutostart(), CheckOnClick = true };
        auto.CheckedChanged += (_, _) => SetAutostart(auto.Checked);
        menu.Items.Add(auto);
        menu.Items.Add("Dziennik rdzenia", null, (_, _) =>
        {
            if (File.Exists(CoreHost.LogPath)) OpenExternal(CoreHost.LogPath);
        });
        menu.Items.Add("Folder aplikacji", null, (_, _) => OpenExternal(CoreHost.AppDir));
        menu.Items.Add(new ToolStripSeparator());
        menu.Items.Add("Zakończ (rój na tym komputerze zostanie zatrzymany)", null, (_, _) => ExitApp());
        _tray.ContextMenuStrip = menu;
        _tray.DoubleClick += (_, _) => ShowWindow();
        _tray.Visible = true;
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

    private static bool IsAutostart()
    {
        using var k = Registry.CurrentUser.OpenSubKey(RunKey);
        return k?.GetValue("IamTheSwarm") != null;
    }

    private static void SetAutostart(bool on)
    {
        using var k = Registry.CurrentUser.CreateSubKey(RunKey);
        if (on) k.SetValue("IamTheSwarm", $"\"{Environment.ProcessPath}\" --tray");
        else k.DeleteValue("IamTheSwarm", false);
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing) _tray.Dispose();
        base.Dispose(disposing);
    }
}
