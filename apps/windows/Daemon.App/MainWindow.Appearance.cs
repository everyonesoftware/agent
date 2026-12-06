using Daemon.Core;
using EveryoneSoftware.WindowsCommon;
using Microsoft.UI.System;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Automation.Peers;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media;
using Microsoft.UI.Xaml.Media.Imaging;

namespace Daemon.App;

public sealed partial class MainWindow
{
    private readonly DaemonAppearance appearance = LocalSettings.Appearance;
    private readonly DaemonPalette palette;
    private DaemonTheme selectedTheme;
    private readonly List<Border> settingsCards = [];
    private readonly List<(Border Card, TextBlock Label, SolidColorBrush Swatch, DaemonTheme Theme)> themePreviews = [];
    private ThemeSettings? themeSettings;
    private RunningTaskbarIdentity? taskbarIdentity;
    private SolidColorBrush Accent => palette[PaletteRole.Accent];
    private SolidColorBrush Muted => palette[PaletteRole.Muted];
    private SolidColorBrush SelectedConversation => palette[PaletteRole.Selection];
    private SolidColorBrush ActiveSettings => palette[PaletteRole.Field];

    internal void AttachTaskbarIdentity() => taskbarIdentity = RunningTaskbarIdentity.Attach(this, selectedTheme);

    private void WireAppearance()
    {
        themeSettings = ThemeSettings.CreateForWindowId(AppWindow.Id);
        themeSettings.Changed += OnContrastChanged;
        Closed += (_, _) =>
        {
            themeSettings.Changed -= OnContrastChanged;
            themeSettings = null;
        };
        var choices = new RadioButtons { MaxColumns = 1 };
        AutomationProperties.SetName(choices, "Appearance theme");
        var host = C<StackPanel>("AppearanceChoices");
        host.Children.Add(choices);
        host.SizeChanged += (_, e) => choices.MaxColumns = e.NewSize.Width >= 450 ? 2 : 1;
        foreach (var theme in palette.Themes)
        {
            var image = new Image { Source = LoadThemeImage(theme), Width = 30, Height = 30 };
            var label = new TextBlock { Text = theme.Name, VerticalAlignment = VerticalAlignment.Center };
            var swatch = new SolidColorBrush(theme[PaletteRole.Accent]);
            var dot = new Border { Background = swatch, Height = 8, Width = 8, CornerRadius = new CornerRadius(4) };
            var row = new StackPanel { Orientation = Orientation.Horizontal, Spacing = 8, Children = { image, label, dot } };
            AutomationProperties.SetAccessibilityView(row, AccessibilityView.Raw);
            var preview = new Border { Child = row, Padding = new Thickness(6, 2, 9, 2), BorderThickness = new Thickness(1), CornerRadius = new CornerRadius(6) };
            var choice = new RadioButton { Content = preview, Tag = theme, MinHeight = 42 };
            AutomationProperties.SetName(choice, theme.Name);
            themePreviews.Add((preview, label, swatch, theme));
            choices.Items.Add(choice);
            if (theme == selectedTheme) choices.SelectedItem = choice;
        }
        choices.SelectionChanged += (_, _) =>
        {
            if (closed || choices.SelectedItem is not RadioButton { Tag: DaemonTheme choice } || choice == selectedTheme) return;
            try { appearance.Save(choice.Id); }
            catch (Exception error) when (error is IOException or UnauthorizedAccessException)
            {
                choices.SelectedItem = choices.Items.OfType<RadioButton>().Single(item => Equals(item.Tag, selectedTheme));
                SetSettingsText("AppearanceFeedback", "Couldn’t save the theme on this device. Try again.");
                return;
            }
            selectedTheme = choice;
            SetSettingsText("AppearanceFeedback", "");
            ApplyAppearance();
            ApplyBrandArtwork();
            taskbarIdentity?.SetTheme(selectedTheme);
        };
        ApplyAppearance();
        ApplyBrandArtwork();
    }

    private void OnContrastChanged(ThemeSettings sender, object args) =>
        DispatcherQueue.TryEnqueue(() => { if (!closed) ApplyAppearance(); });

    private void ApplyAppearance()
    {
        bool highContrast = themeSettings?.HighContrast == true;
        palette.Apply(selectedTheme, highContrast);
        UsageHistoryPlot.Panel.Color = palette[PaletteRole.Surface].Color;
        UsageHistoryPlot.Ink.Color = palette[PaletteRole.Text].Color;
        UsageHistoryPlot.Subtle.Color = Muted.Color;
        UsageHistoryPlot.Rule.Color = palette[PaletteRole.Border].Color;
        UsageHistoryPlot.Accent.Color = Accent.Color;
        UsageHistoryPlot.Amber.Color = palette[PaletteRole.Warning].Color;
        var theme = selectedTheme;
        // Shared components keep their own system contrast dictionaries; only update their normal badge colors.
        foreach (var card in settingsCards) SettingsCard.SetBadgeColors(card, theme[PaletteRole.Selection], theme[PaletteRole.Accent]);
        updatesPanel.SetBadgeColors(theme[PaletteRole.Selection], theme[PaletteRole.Accent]);
        if (updatesPanel.View is Border updateCard)
        {
            updateCard.Background = palette[PaletteRole.Surface];
            updateCard.BorderBrush = palette[PaletteRole.Border];
        }
        foreach (var (card, label, swatch, preview) in themePreviews)
        {
            card.Background = highContrast ? palette[PaletteRole.Background] : new SolidColorBrush(preview[PaletteRole.Surface]);
            card.BorderBrush = highContrast ? palette[PaletteRole.Border] : new SolidColorBrush(preview[PaletteRole.Border]);
            label.Foreground = highContrast ? palette[PaletteRole.Text] : new SolidColorBrush(preview[PaletteRole.Text]);
            swatch.Color = highContrast ? Accent.Color : preview[PaletteRole.Accent];
        }
        var caption = AppWindow.TitleBar;
        caption.ButtonBackgroundColor = caption.ButtonInactiveBackgroundColor = palette[PaletteRole.Surface].Color;
        caption.ButtonForegroundColor = palette[PaletteRole.Text].Color;
        caption.ButtonInactiveForegroundColor = Muted.Color;
        caption.ButtonHoverBackgroundColor = palette[PaletteRole.Field].Color;
        caption.ButtonHoverForegroundColor = palette[PaletteRole.Text].Color;
        caption.ButtonPressedBackgroundColor = palette[PaletteRole.PrimaryBackground].Color;
        caption.ButtonPressedForegroundColor = palette[PaletteRole.OnAccent].Color;

        var links = (ResourceDictionary)C<StackPanel>("Changelog").Resources.ThemeDictionaries["Default"];
        foreach (var suffix in new[] { "", "PointerOver", "Pressed" })
        {
            ((SolidColorBrush)links["HyperlinkButtonBackground" + suffix]).Color = theme[suffix == "" ? PaletteRole.Field : PaletteRole.Selection];
            ((SolidColorBrush)links["HyperlinkButtonBorderBrush" + suffix]).Color = theme[suffix == "" ? PaletteRole.Border : PaletteRole.Accent];
            ((SolidColorBrush)links["HyperlinkButtonForeground" + suffix]).Color = theme[PaletteRole.Accent];
        }
        var sidebar = (ResourceDictionary)C<Grid>("SidebarContent").Resources.ThemeDictionaries["Dark"];
        foreach (var suffix in new[] { "", "PointerOver", "Pressed" })
        {
            ((SolidColorBrush)sidebar["ToggleButtonForegroundChecked" + suffix]).Color = theme[PaletteRole.Accent];
            ((SolidColorBrush)sidebar["ToggleButtonBackgroundChecked" + suffix]).Color = theme[suffix == "" ? PaletteRole.Field : PaletteRole.Selection];
        }
    }

    private static BitmapImage LoadThemeImage(DaemonTheme theme) => new(new Uri(theme.Artwork(".png")));

    private static BitmapImage LoadBrandImage(DaemonTheme theme) => theme.Id == DaemonAppearance.DefaultId
        ? new BitmapImage(new Uri(Path.Combine(AppContext.BaseDirectory, "Assets", "Daemon.png"))) : LoadThemeImage(theme);

    private void ApplyBrandArtwork()
    {
        var image = LoadBrandImage(selectedTheme);
        C<Image>("AppIcon").Source = image;
        C<Image>("SignInIcon").Source = image;
        AppWindow.SetIcon(selectedTheme.Id == DaemonAppearance.DefaultId
            ? Path.Combine(AppContext.BaseDirectory, "Assets", "Daemon.ico") : selectedTheme.Artwork(".ico"));
    }
}
