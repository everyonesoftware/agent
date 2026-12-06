using System.Globalization;
using System.Runtime.InteropServices;
using System.Text.Json;
using Daemon.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Media;
using Windows.UI;

namespace Daemon.App;

internal enum PaletteRole { Background, Surface, Field, Border, Text, Muted, Accent, OnAccent, Selection, IconBackground, Warning, Danger, PrimaryBackground }

internal sealed record DaemonTheme(string Id, string Name, Color[] Colors)
{
    public Color this[PaletteRole key] => Colors[(int)key];
    public string Artwork(string extension) => Path.Combine(DaemonPalette.AssetDirectory, Id + extension);
}

internal sealed class DaemonPalette
{
    internal static string AssetDirectory => Path.Combine(AppContext.BaseDirectory, "Assets", "Daemon");
    internal IReadOnlyList<DaemonTheme> Themes { get; }
    private readonly Dictionary<PaletteRole, SolidColorBrush> brushes = new();
    internal SolidColorBrush this[PaletteRole key] => brushes[key];

    internal DaemonPalette(ResourceDictionary resources)
    {
        Themes = ReadThemes();
        foreach (var role in Enum.GetValues<PaletteRole>())
            resources["Daemon" + role] = brushes[role] = new SolidColorBrush(Themes[0][role]);
    }

    private static IReadOnlyList<DaemonTheme> ReadThemes()
    {
        using var document = JsonDocument.Parse(File.ReadAllText(Path.Combine(AssetDirectory, "themes.json")));
        var root = document.RootElement;
        var themes = root.GetProperty("themes").EnumerateArray().ToDictionary(item => item.GetProperty("id").GetString()!, StringComparer.Ordinal);
        if (root.GetProperty("default").GetString() != DaemonAppearance.DefaultId || themes.Count != DaemonAppearance.Ids.Count)
            throw new InvalidDataException("Expected the six bundled Daemon themes, with Red fox as default.");
        return DaemonAppearance.Ids.Select(id =>
        {
            var item = themes[id];
            var colors = Enum.GetValues<PaletteRole>().Select(role => role switch
            {
                PaletteRole.Warning => ParseColor("#d8bd89"),
                PaletteRole.Danger => ParseColor("#f2aaa2"),
                PaletteRole.PrimaryBackground => ParseColor(item.GetProperty("accent").GetString()!),
                _ => ParseColor(item.GetProperty(JsonNamingPolicy.CamelCase.ConvertName(role.ToString())).GetString()!)
            }).ToArray();
            return new DaemonTheme(id, item.GetProperty("name").GetString()!, colors);
        }).ToArray();
    }

    private static Color ParseColor(string value)
    {
        if (value.Length != 7 || value[0] != '#') throw new InvalidDataException("Expected #RRGGBB theme color.");
        uint rgb = uint.Parse(value.AsSpan(1), NumberStyles.AllowHexSpecifier, CultureInfo.InvariantCulture);
        return Color.FromArgb(255, (byte)(rgb >> 16), (byte)(rgb >> 8), (byte)rgb);
    }

    internal void Apply(DaemonTheme theme, bool highContrast)
    {
        // Update existing brush objects: runtime XAML, shared chrome and generated content keep their references.
        foreach (var (role, brush) in brushes)
            brush.Color = highContrast ? SystemColor(role switch
            {
                PaletteRole.Field => 15, // ButtonFace
                PaletteRole.Border => 18, // ButtonText
                PaletteRole.Accent => 26, // Hotlight
                PaletteRole.PrimaryBackground => 13, // Highlight
                PaletteRole.OnAccent => 14, // HighlightText
                PaletteRole.Text or PaletteRole.Muted or PaletteRole.Warning or PaletteRole.Danger => 8, // WindowText
                _ => 5 // Window
            }) : theme[role];
    }

    internal static Color SystemColor(int index)
    {
        uint rgb = GetSysColor(index);
        return Color.FromArgb(255, (byte)rgb, (byte)(rgb >> 8), (byte)(rgb >> 16));
    }

    [DllImport("user32.dll", ExactSpelling = true)]
    private static extern uint GetSysColor(int index);
}
