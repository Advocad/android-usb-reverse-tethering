# USB Relay 0.5.0-alpha.3

USB Relay shares your computer's internet with Android over USB. This release adds Turkish, clearer guidance in both apps, and more dependable reconnects.

## What's changed

- The Android and Windows apps are available in Turkish. They follow the system language.
- Both apps say what to do next at each stage of a connection. The Windows app adds screen-reader labels, keyboard focus indicators, and support for contrast themes. The Android app supports larger text.
- The phone can connect while another app is pinned to its screen.
- A new ADB path in the Windows app works without a restart.
- Addresses in `100.64.0.0/10`, including Tailscale, now need the local network permission. The computer's own addresses stay blocked when they change during a session.
- Built with Go 1.27.5, which fixes four standard library vulnerabilities.

## Downloads

| Computer | Asset suffix |
| --- | --- |
| Windows x64 | `-windows-x64-setup.exe` or `-windows-x64-portable.zip` |
| Linux x86-64 | `-linux-x64-cli.tar.gz` |
| Linux ARM64 | `-linux-arm64-cli.tar.gz` |
| macOS Intel | `-macos-x64-cli.tar.gz` |
| macOS Apple silicon | `-macos-arm64-cli.tar.gz` |

Verify downloads with `SHA256SUMS.txt`. The standalone signed Android APK, build metadata, and corresponding source archive are available below.

[Windows setup](https://github.com/enesoglu/android-usb-reverse-tethering/blob/main/docs/INSTALLATION.md) · [Linux and macOS setup](https://github.com/enesoglu/android-usb-reverse-tethering/blob/main/docs/INSTALLATION-CLI.md) · [Verification and limits](https://github.com/enesoglu/android-usb-reverse-tethering/blob/main/docs/verification.md)

The terminal app was tested on Linux and macOS in CI with simulated ADB devices. Physical phone testing on these hosts remains pending. This release shares IPv4 TCP and UDP, requires Android 10 or newer, and supports one active phone. Throughput varies by USB link, phone, and network. Windows binaries are unsigned.

GPL-3.0-only, no warranty.
