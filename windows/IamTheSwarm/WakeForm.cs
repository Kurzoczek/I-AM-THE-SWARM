using System.Net.Http;
using System.Text;
using System.Text.Json;

namespace IamTheSwarm;

/// <summary>
/// Uruchomienie automatyczne (logowanie, połączenie z siecią): rdzeń czeka na zgodę na dołączenie.
/// Małe okienko w rogu ekranu: „Dołącz” / „Nie teraz”. Zgoda koordynatora zamyka je samo.
/// W trybie „dołącz bez pytania” okienko się nie pokazuje; w trybie „nie uruchamiaj” aplikacja się zamyka.
/// </summary>
public sealed class WakeForm : Form
{
    private static readonly HttpClient Http = new() { Timeout = TimeSpan.FromSeconds(3) };
    private readonly string _gate = $"http://127.0.0.1:{CoreHost.Port}/api/local/gate";
    private readonly Label _title = new() { AutoSize = false, Dock = DockStyle.Top, Height = 34, Font = new Font("Segoe UI", 11f, FontStyle.Bold) };
    private readonly Label _msg = new() { AutoSize = false, Dock = DockStyle.Fill, Font = new Font("Segoe UI", 9.5f) };
    private readonly System.Windows.Forms.Timer _timer = new() { Interval = 1500 };
    private bool _reveal;
    private DateTime _started = DateTime.UtcNow;

    public bool Joined { get; private set; }

    /// <summary>Decyzja zapadła (okno mogło się wcale nie pokazać).</summary>
    public event Action? Finished;
    private bool _finished;

    private void Finish(bool joined)
    {
        if (_finished) return;
        _finished = true;
        Joined = joined;
        _timer.Stop();
        if (Visible) Hide();
        Finished?.Invoke();
    }

    public WakeForm()
    {
        Text = "I am THE SWARM";
        FormBorderStyle = FormBorderStyle.FixedToolWindow;
        TopMost = true;
        ShowInTaskbar = true;
        StartPosition = FormStartPosition.Manual;
        Width = 420; Height = 190;
        BackColor = Color.FromArgb(22, 14, 32);
        ForeColor = Color.FromArgb(232, 220, 250);
        Padding = new Padding(14, 10, 14, 10);
        var wa = Screen.PrimaryScreen?.WorkingArea ?? new Rectangle(0, 0, 1280, 800);
        Location = new Point(wa.Right - Width - 16, wa.Bottom - Height - 16);

        var buttons = new FlowLayoutPanel { Dock = DockStyle.Bottom, Height = 40, FlowDirection = FlowDirection.RightToLeft };
        var no = new Button { Text = "Nie teraz", Width = 110, Height = 30, FlatStyle = FlatStyle.Flat };
        var join = new Button { Text = "Dołącz", Width = 110, Height = 30, FlatStyle = FlatStyle.Flat, BackColor = Color.FromArgb(124, 77, 255) };
        join.Click += async (_, _) => { await Post("join"); Finish(true); };
        no.Click += async (_, _) => { await Post("decline"); Finish(false); };
        FormClosing += (_, e) => { if (!_finished) { e.Cancel = true; _ = Post("decline"); Finish(false); } };
        buttons.Controls.Add(no);
        buttons.Controls.Add(join);
        Controls.Add(_msg);
        Controls.Add(_title);
        Controls.Add(buttons);
        _title.Text = "Dołączyć ten komputer do roju?";
        _msg.Text = "Komputer wrócił do sieci roju. Zgodę możesz dać tutaj albo w panelu koordynatora.";
        _timer.Tick += async (_, _) => await Poll();
        _timer.Start();
    }

    private async Task Post(string action)
    {
        try { await Http.PostAsync(_gate, new StringContent($"{{\"action\":\"{action}\"}}", Encoding.UTF8, "application/json")); } catch { }
    }

    private async Task Poll()
    {
        try
        {
            using var doc = JsonDocument.Parse(await Http.GetStringAsync(_gate));
            var r = doc.RootElement;
            bool gated = r.GetProperty("gated").GetBoolean();
            string mode = r.TryGetProperty("mode", out var m) ? m.GetString() ?? "ask" : "ask";
            string cluster = r.TryGetProperty("cluster", out var c) ? c.GetString() ?? "" : "";
            string msg = r.TryGetProperty("message", out var mm) ? mm.GetString() ?? "" : "";
            if (!gated) { Finish(true); return; }      // zgoda koordynatora / tryb auto
            if (mode == "off") { Finish(false); return; } // nie uruchamiaj się samo
            if (!_reveal)
            {
                _reveal = true;
                Show();
            }
            if (cluster.Length > 0) _title.Text = $"Dołączyć ten komputer do roju „{cluster}”?";
            if (msg.Length > 0) _msg.Text = "Komputer wrócił do sieci roju.\n" + msg;
        }
        catch
        {
            // rdzeń jeszcze się uruchamia
            if ((DateTime.UtcNow - _started).TotalSeconds > 90) Finish(false);
        }
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing) _timer.Dispose();
        base.Dispose(disposing);
    }
}
