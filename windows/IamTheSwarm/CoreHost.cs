using System.Diagnostics;
using System.Reflection;
using System.Runtime.InteropServices;
using System.Security.Cryptography;

namespace IamTheSwarm;

/// <summary>
/// Uruchamia rdzeń roju (swarm-core.exe) w tle, bez okna konsoli, pilnuje go
/// (restart po awarii) i dba, by po zamknięciu aplikacji nie zostały procesy
/// (obiekt zadania Windows: zamknięcie aplikacji = zamknięcie rdzenia i llama-server).
/// </summary>
public sealed class CoreHost : IDisposable
{
    [DllImport("kernel32.dll", SetLastError = true)]
    private static extern uint SetThreadExecutionState(uint esFlags);
    private const uint ES_CONTINUOUS = 0x80000000;
    private const uint ES_SYSTEM_REQUIRED = 0x00000001;
    public const int Port = 7700;
    public static string AppDir => Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "IamTheSwarm");
    public static string LogPath => Path.Combine(AppDir, "swarm.log");

    private Process? _proc;

    /// <summary>Rdzeń uruchomiony automatycznie – w trybie „zapytaj” czeka na zgodę na dołączenie.</summary>
    public volatile bool AutoStart;

    /// <summary>Rdzeń zakończył się kodem 64 – zamknięcie aplikacji zdalnie z panelu roju.</summary>
    public event Action? QuitRequested;

    /// <summary>Rdzeń pobrał aktualizację (kod 76) – aplikacja podmienia pliki i uruchamia się ponownie.</summary>
    public event Action? UpdateReady;
    public static string UpdateDir => Path.Combine(AppDir, "update");
    private volatile bool _stopping;
    private Thread? _watch;
    private readonly IntPtr _job;
    private readonly object _logLock = new();

    public CoreHost()
    {
        Directory.CreateDirectory(AppDir);
        _job = CreateKillOnCloseJob();
    }

    public void Start()
    {
        _stopping = false;
        if (Lang.KeepScreenOn()) SetThreadExecutionState(ES_CONTINUOUS | ES_SYSTEM_REQUIRED);
        _watch = new Thread(WatchLoop) { IsBackground = true, Name = "swarm-core" };
        _watch.Start();
    }

    public void Stop()
    {
        _stopping = true;
        SetThreadExecutionState(ES_CONTINUOUS);
        try
        {
            if (_proc is { HasExited: false })
            {
                _proc.Kill(entireProcessTree: true);
                _proc.WaitForExit(3000);
            }
        }
        catch { }
    }

    public void Dispose()
    {
        Stop();
        if (_job != IntPtr.Zero) CloseHandle(_job);
    }

    /// <summary>Rozpakowuje wbudowany rdzeń (lub bierze plik obok exe).</summary>
    private static string PrepareCore()
    {
        var exeDir = AppContext.BaseDirectory;
        var side = Path.Combine(exeDir, "swarm-core.exe");
        if (File.Exists(side)) return side;

        var binDir = Path.Combine(AppDir, "bin");
        Directory.CreateDirectory(binDir);
        var target = Path.Combine(binDir, "swarm-core.exe");
        using var res = Assembly.GetExecutingAssembly().GetManifestResourceStream("swarm-core.exe")
            ?? throw new FileNotFoundException("W aplikacji brak wbudowanego rdzenia swarm-core.exe");
        using var ms = new MemoryStream();
        res.CopyTo(ms);
        var data = ms.ToArray();
        if (!File.Exists(target) || !SHA256.HashData(File.ReadAllBytes(target)).SequenceEqual(SHA256.HashData(data)))
        {
            File.WriteAllBytes(target + ".new", data);
            File.Move(target + ".new", target, overwrite: true);
        }
        return target;
    }

    private void WatchLoop()
    {
        int backoff = 2000;
        while (!_stopping)
        {
            var started = DateTime.UtcNow;
            try
            {
                var core = PrepareCore();
                var psi = new ProcessStartInfo(core, $"-port {Port}" + (AutoStart ? " -autostart" : ""))
                {
                    UseShellExecute = false,
                    CreateNoWindow = true,
                    RedirectStandardOutput = true,
                    RedirectStandardError = true,
                    WorkingDirectory = AppDir,
                };
                // silnik llama.cpp dostarczony razem z aplikacją (folder „llama” obok exe)
                var llamaDir = Path.Combine(AppContext.BaseDirectory, "llama");
                var ls = Path.Combine(llamaDir, "llama-server.exe");
                var rpc = Path.Combine(llamaDir, "rpc-server.exe");
                if (!File.Exists(rpc)) rpc = Path.Combine(llamaDir, "ggml-rpc-server.exe"); // nowsze llama.cpp
                if (File.Exists(ls)) psi.Environment["SWARM_LLAMA_SERVER"] = ls;
                if (File.Exists(rpc)) psi.Environment["SWARM_RPC_SERVER"] = rpc;
                psi.Environment["SWARM_SHELL"] = "windows";
                psi.Environment["SWARM_UPDATE_DIR"] = UpdateDir;
                psi.Environment["SWARM_LANG"] = Lang.FromConfigOrSystem();

                var p = new Process { StartInfo = psi, EnableRaisingEvents = true };
                p.OutputDataReceived += (_, e) => { if (e.Data != null) Log(e.Data); };
                p.ErrorDataReceived += (_, e) => { if (e.Data != null) Log(e.Data); };
                Log("=== start rdzenia ===");
                p.Start();
                if (_job != IntPtr.Zero) AssignProcessToJobObject(_job, p.Handle);
                p.BeginOutputReadLine();
                p.BeginErrorReadLine();
                _proc = p;
                p.WaitForExit();
                Log($"=== rdzeń zakończył działanie (kod {p.ExitCode}) ===");
                if (p.ExitCode == 64) { _stopping = true; QuitRequested?.Invoke(); break; }
                if (p.ExitCode == 76) { _stopping = true; UpdateReady?.Invoke(); break; }
                if (p.ExitCode == 75) { AutoStart = false; backoff = 500; } // zdalny restart
            }
            catch (Exception ex)
            {
                Log("Błąd uruchamiania rdzenia: " + ex.Message);
            }
            if (_stopping) break;
            if ((DateTime.UtcNow - started).TotalSeconds > 60) backoff = 2000;
            Thread.Sleep(backoff);
            backoff = Math.Min(backoff * 2, 30000);
        }
    }

    private void Log(string line)
    {
        lock (_logLock)
        {
            try
            {
                var fi = new FileInfo(LogPath);
                if (fi.Exists && fi.Length > 2_000_000)
                    File.Move(LogPath, LogPath + ".1", overwrite: true);
                File.AppendAllText(LogPath, $"{DateTime.Now:HH:mm:ss} {line}{Environment.NewLine}");
            }
            catch { }
        }
    }

    // ---------- obiekt zadania (kill-on-close) ----------

    [StructLayout(LayoutKind.Sequential)]
    private struct JOBOBJECT_BASIC_LIMIT_INFORMATION
    {
        public long PerProcessUserTimeLimit;
        public long PerJobUserTimeLimit;
        public uint LimitFlags;
        public UIntPtr MinimumWorkingSetSize;
        public UIntPtr MaximumWorkingSetSize;
        public uint ActiveProcessLimit;
        public UIntPtr Affinity;
        public uint PriorityClass;
        public uint SchedulingClass;
    }

    [StructLayout(LayoutKind.Sequential)]
    private struct IO_COUNTERS
    {
        public ulong ReadOperationCount, WriteOperationCount, OtherOperationCount;
        public ulong ReadTransferCount, WriteTransferCount, OtherTransferCount;
    }

    [StructLayout(LayoutKind.Sequential)]
    private struct JOBOBJECT_EXTENDED_LIMIT_INFORMATION
    {
        public JOBOBJECT_BASIC_LIMIT_INFORMATION BasicLimitInformation;
        public IO_COUNTERS IoInfo;
        public UIntPtr ProcessMemoryLimit;
        public UIntPtr JobMemoryLimit;
        public UIntPtr PeakProcessMemoryUsed;
        public UIntPtr PeakJobMemoryUsed;
    }

    [DllImport("kernel32.dll", CharSet = CharSet.Unicode)]
    private static extern IntPtr CreateJobObject(IntPtr lpJobAttributes, string? lpName);

    [DllImport("kernel32.dll")]
    private static extern bool SetInformationJobObject(IntPtr hJob, int infoClass, ref JOBOBJECT_EXTENDED_LIMIT_INFORMATION info, uint cbInfo);

    [DllImport("kernel32.dll")]
    private static extern bool AssignProcessToJobObject(IntPtr hJob, IntPtr hProcess);

    [DllImport("kernel32.dll")]
    private static extern bool CloseHandle(IntPtr h);

    private static IntPtr CreateKillOnCloseJob()
    {
        try
        {
            var job = CreateJobObject(IntPtr.Zero, null);
            if (job == IntPtr.Zero) return IntPtr.Zero;
            var info = new JOBOBJECT_EXTENDED_LIMIT_INFORMATION();
            info.BasicLimitInformation.LimitFlags = 0x2000; // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
            SetInformationJobObject(job, 9, ref info, (uint)Marshal.SizeOf<JOBOBJECT_EXTENDED_LIMIT_INFORMATION>());
            return job;
        }
        catch { return IntPtr.Zero; }
    }
}
