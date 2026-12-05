using System.Globalization;

namespace IamTheSwarm;

public static class Lang
{
    private static readonly Dictionary<string, string> Supported = new()
    {
        ["pl"] = "Polski",
        ["en"] = "English",
        ["zh"] = "中文",
        ["hi"] = "हिन्दी",
        ["es"] = "Español",
        ["fr"] = "Français",
        ["uk"] = "Українська",
    };

    public static string Normalize(string? language)
    {
        var code = (language ?? "").Trim().ToLowerInvariant().Split(['-', '_', '.', '@'])[0];
        if (code == "ua") code = "uk";
        return Supported.ContainsKey(code) ? code : "";
    }

    public static string FromConfigOrSystem()
    {
        try
        {
            var config = Path.Combine(CoreHost.AppDir, "..", "IamTheSwarm", "config", "config.json");
            var candidates = new[] { config, Path.Combine(CoreHost.AppDir, "config.json"), Path.Combine(CoreHost.AppDir, "swarm", "config.json") };
            foreach (var path in candidates)
            {
                if (!File.Exists(path)) continue;
                using var doc = System.Text.Json.JsonDocument.Parse(File.ReadAllText(path));
                if (doc.RootElement.TryGetProperty("lang", out var lang))
                {
                    var code = Normalize(lang.GetString());
                    if (code != "") return code;
                }
            }
        }
        catch { }

        var system = Normalize(CultureInfo.CurrentUICulture.Name);
        return system != "" ? system : "en";
    }

    public static bool KeepScreenOn()
    {
        try
        {
            var candidates = new[]
            {
                Path.Combine(CoreHost.AppDir, "config.json"),
                Path.Combine(CoreHost.AppDir, "swarm", "config.json"),
                Path.Combine(CoreHost.AppDir, "..", "IamTheSwarm", "config", "config.json"),
            };
            foreach (var path in candidates)
            {
                if (!File.Exists(path)) continue;
                using var doc = System.Text.Json.JsonDocument.Parse(File.ReadAllText(path));
                if (doc.RootElement.TryGetProperty("keepScreenOn", out var keep))
                    return keep.ValueKind == System.Text.Json.JsonValueKind.True;
            }
        }
        catch { }
        return false;
    }
}
