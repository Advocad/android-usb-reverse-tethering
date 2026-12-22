using System;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Threading;
using System.Windows;
using System.Windows.Controls;

namespace UsbRelayDesktop;

internal sealed class SetupWindow : Window
{
    private readonly CancellationTokenSource cancel = new();
    private readonly TextBlock status;
    private readonly Button download;
    private readonly CheckBox consent;
    private readonly ProgressBar progress;
    internal SetupWindow()
    {
        Title = UiText.Get("SetupTitle");
        Width = 720;
        Height = Math.Min(790, SystemParameters.WorkArea.Height - 40);
        MinHeight = 500;
        WindowStartupLocation = WindowStartupLocation.CenterOwner;
        SetResourceReference(BackgroundProperty, "Surface");
        SetResourceReference(ForegroundProperty, "Text");
        var content = new StackPanel { Margin = new Thickness(30) };
        Content = new ScrollViewer { Content = content, VerticalScrollBarVisibility = ScrollBarVisibility.Auto };
        AddText(content, UiText.Get("SetupHeading"), 28, true);
        AddText(content, UiText.Get("SetupIntro"), 14);
        AddText(content, UiText.Get("SetupStep1Heading"), 20, true);
        string found = PlatformTools.FindExisting();
        status = AddText(content, found != "" ? UiText.Get("SetupToolsDetected") : UiText.Get("SetupToolsNeeded"), 14);
        consent = new CheckBox { Content = UiText.Get("SetupConsent"), Margin = new Thickness(0, 12, 0, 8) };
        content.Children.Add(consent);
        var terms = new Button { Content = UiText.Get("SetupReadTerms"), HorizontalAlignment = HorizontalAlignment.Left, Margin = new Thickness(0, 0, 0, 8) };
        terms.Click += (s, e) => Open(PlatformTools.Config.TermsUrl);
        content.Children.Add(terms);
        download = new Button { Content = UiText.Get("SetupDownloadTools"), HorizontalAlignment = HorizontalAlignment.Left, IsEnabled = found == "" };
        download.Click += Download;
        content.Children.Add(download);
        progress = new ProgressBar { Minimum = 0, Maximum = 100, Height = 7, Margin = new Thickness(0, 12, 0, 6) };
        content.Children.Add(progress);
        AddText(content, UiText.Get("SetupDownloadNote"), 12);
        AddText(content, UiText.Get("SetupStep2Heading"), 20, true);
        AddText(content, UiText.Get("SetupPhoneInstructions"), 14);
        AddText(content, UiText.Get("SetupStep3Heading"), 20, true);
        AddText(content, string.Format(CultureInfo.CurrentCulture, UiText.Get("SetupConnectInstructions"), UiText.Get("TrustAndConnect")), 14);
        AddText(content, UiText.Get("SetupStep4Heading"), 20, true);
        AddText(content, string.Format(CultureInfo.CurrentCulture, UiText.Get("SetupVpnInstructions"), UiText.Get("ConnectSecurely")), 14);
        var guide = new Button { Content = UiText.Get("SetupOpenGuide"), HorizontalAlignment = HorizontalAlignment.Left, Margin = new Thickness(0, 16, 0, 8) };
        guide.Click += (s, e) => Open(Path.Combine(AppContext.BaseDirectory, "START-HERE.html"));
        content.Children.Add(guide);
        var done = new Button { Content = UiText.Get("SetupDone"), HorizontalAlignment = HorizontalAlignment.Right, Margin = new Thickness(0, 8, 0, 0) };
        done.Click += (s, e) => { PlatformTools.CompleteSetup(); Close(); };
        content.Children.Add(done);
        Closed += (s, e) => cancel.Cancel();
    }
    private static TextBlock AddText(Panel panel, string text, int size, bool bold = false)
    {
        var block = new TextBlock { Text = text, FontSize = size, FontWeight = bold ? FontWeights.SemiBold : FontWeights.Normal, TextWrapping = TextWrapping.Wrap, Margin = new Thickness(0, bold ? 18 : 8, 0, 4) };
        block.SetResourceReference(TextBlock.ForegroundProperty, bold ? "Text" : "Muted");
        panel.Children.Add(block);
        return block;
    }
    private async void Download(object sender, RoutedEventArgs e)
    {
        if (consent.IsChecked != true)
        {
            status.Text = UiText.Get("SetupConsentRequired");
            return;
        }
        download.IsEnabled = false;
        try
        {
            status.Text = UiText.Get("SetupDownloading");
            await PlatformTools.DownloadAsync(new Progress<double>(value => progress.Value = value), cancel.Token);
            status.Text = UiText.Get("SetupToolsReady");
        }
        catch (OperationCanceledException) { status.Text = UiText.Get("SetupDownloadCancelled"); download.IsEnabled = true; }
        catch (Exception error) { status.Text = error.Message; download.IsEnabled = true; }
    }
    internal static void Open(string target)
    {
        try
        {
            Process.Start(new ProcessStartInfo(target) { UseShellExecute = true });
        }
        catch (Exception) { MessageBox.Show(UiText.Get("SetupOpenFailed"), UiText.Get("AppTitle"), MessageBoxButton.OK, MessageBoxImage.Information); }
    }
}
