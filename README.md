<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/readme-banner-dark.png">
  <img src="docs/brand/readme-banner-light.png" alt="Imperk By NidusByte" width="860">
</picture>

# Imperk

**Power. Time. Control.**

Schedule a shutdown, restart, or sleep, then forget about it. A small, native desktop timer for Windows, Linux, and macOS, written in Go. Imperk is a NidusByte brand.

[![Go desktop builds](https://github.com/NidusByte-Tech/imperk/actions/workflows/go-desktop.yml/badge.svg)](https://github.com/NidusByte-Tech/imperk/actions/workflows/go-desktop.yml)
[![Latest release](https://img.shields.io/github/v/release/NidusByte-Tech/imperk?label=release&color=0d0d0d)](https://github.com/NidusByte-Tech/imperk/releases/latest)
![Version](https://img.shields.io/badge/version-2.2.0-262626)
[![License: GPL v3](https://img.shields.io/badge/license-GPL--3.0-262626)](LICENSE)
![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)
![Fyne](https://img.shields.io/badge/UI-Fyne%20v2.8-262626)
![Built with Codnect](https://img.shields.io/badge/built%20with-Codnect-111827)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-555)

[Download](#download) · [See it in action](#see-it-in-action) · [Features](#features) · [Settings](#settings) · [Build from source](#build-from-source) · [Acknowledgements](#acknowledgements) · [License](#license)

<br>

<img src="docs/screenshots/hero.png" alt="Imperk in the light theme with the dark countdown and the compact widget" width="860">

</div>

---

## About

Imperk turns your computer off, restarts it, or puts it to sleep when you choose. Pick an action, set a delay or a clock time, and watch the countdown in a clean window or a slim always-on-top widget. Minimize it to the system tray and it keeps working in the background.

> [!NOTE]
> **Imperk, first released as PC Closer, is my first application developed with Go.** It began as a Tauri app (Rust, React, and TypeScript) and was rewritten in Go, with [Fyne](https://fyne.io/) for the interface and the [Codnect](https://github.com/codnect) ecosystem for the application runtime, scheduling, and logging.

## See it in action

<table>
  <tr>
    <td width="60%"><img src="docs/screenshots/anim-start-cancel.gif" alt="Scheduling a restart, then cancelling it: Onyx spreads from the button and the window returns to scheduling"></td>
    <td width="40%"><img src="docs/screenshots/anim-widget-finish.gif" alt="The widget's last 12 seconds: a sweep each second, stronger for the last three, then an Obsidian Shutting down screen"><br><br><img src="docs/screenshots/anim-widget-cancel.gif" alt="Cancelling from the widget: Onyx spreads from the stop button and the time folds away"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Schedule and cancel</b> — the view slides to the countdown; cancelling turns the window Onyx and says what was cancelled</sub></td>
    <td align="center"><sub><b>Widget</b> — a sweep marks each of the last seconds; cancelling folds the time away</sub></td>
  </tr>
  <tr>
    <td colspan="2"><img src="docs/screenshots/anim-finish.gif" alt="The main window's last 12 seconds: the countdown counts out, then the window fades to Obsidian with Shutting down"></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><sub><b>Final seconds</b> — the last 10 seconds are called out, then the window fades to Obsidian while the action starts</sub></td>
  </tr>
</table>

## Features

**Scheduling**

- Shut down, restart, or sleep.
- Run the action after a delay, or at a local clock time that rolls over to tomorrow if it has passed.
- Type the hours, minutes, and seconds, or step them with − and +, the mouse wheel, or the Up and Down arrows; the digits roll to each new value.
- Set 15 minutes, 30 minutes, 1 hour, or 2 hours with one click.
- Repeat a clock time every day or on weekdays. Imperk saves the schedule and continues it the next time it opens.
- See when the action will run before you start (“Runs around Tue, Dec 1 · 22:00”).

**Countdown**

- A progress ring with large, fixed-width digits and the exact scheduled time.
- A notification 5 minutes and 1 minute before the action, so you can save your work.
- **+10 min** moves the action ten minutes later. **Skip this run** passes over one day of a repeating schedule.
- The last 10 seconds are called out (“starts soon”), and you can cancel until the end.
- Cancelling turns the window Onyx, names the cancelled action, and returns you to scheduling.
- When the time is up, the window fades to Obsidian and shows “Shutting down…”, “Restarting…”, or “Going to sleep…”.

**Widget and tray**

- A 380 × 52 always-on-top widget with the countdown, a progress bar, and snooze, cancel, expand, minimize, and close buttons. It opens at the top centre of the screen and can be dragged anywhere; the full view returns to the centre. On Windows the widget has no taskbar button, only the tray icon; the full view brings the button back.
- In the final seconds a wash sweeps across the widget each second, stronger for the last three.
- Optionally switch to the widget as soon as a timer starts.
- Minimize to the system tray and the timer keeps running.
- Only one copy runs at a time; opening Imperk again shows the one that is running.

**Personal**

- Light and dark themes in the Imperk monochrome palette: Obsidian, Onyx, Silver, and white, with no gradients or shadows. Light is the default.
- Space Grotesk for the interface and Manrope for the countdown, with every digit in a fixed-width cell so the time never shifts.
- English and Turkish, including dates and messages.
- 12- or 24-hour clock: follows your system, or choose one.
- Settings and logs live in your user profile, so moving the program keeps them.

**Safe and offline**

- Only fixed, allowlisted system commands run. Closing the app cancels any pending action; a repeating schedule continues when you open it again.
- A dry-run mode lets you try everything without touching your computer.
- The only network access is the update check, which you can turn off. No HTTP listener.
- Native builds for Windows x64, Linux x64, macOS Apple Silicon, and macOS Intel, each with the Imperk icon. The tray icon follows a light or dark taskbar.

## Screenshots

<table>
  <tr>
    <th width="50%">Light</th>
    <th width="50%">Dark</th>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-main.png" alt="Scheduling a shutdown after a delay, light theme"></td>
    <td><img src="docs/screenshots/dark-main.png" alt="Scheduling a shutdown after a delay, dark theme"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-running.png" alt="Shutdown countdown, light theme"></td>
    <td><img src="docs/screenshots/dark-running.png" alt="Sleep countdown, dark theme"></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-settings.png" alt="Settings, light theme"></td>
    <td><img src="docs/screenshots/dark-settings.png" alt="Settings, dark theme"></td>
  </tr>
</table>

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/light-warning.png" alt="Final seconds"></td>
    <td width="50%"><img src="docs/screenshots/light-cancelled.png" alt="Restart cancelled screen"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Final warning</b></sub></td>
    <td align="center"><sub><b>Cancelled</b></sub></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><img src="docs/screenshots/light-done.png" alt="Obsidian screen with Shutting down" width="50%"></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><sub><b>Action starting</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-repeat.png" alt="Countdown of a schedule that repeats every day, with the skip and snooze buttons"></td>
    <td><img src="docs/screenshots/light-clock.png" alt="Scheduling at a clock time, once, every day, or on weekdays"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Repeating schedule</b></sub></td>
    <td align="center"><sub><b>At a clock time</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-main-tr.png" alt="Main window in Turkish"></td>
    <td><img src="docs/screenshots/dark-clock-12h.png" alt="Clock time with AM and PM"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Türkçe</b></sub></td>
    <td align="center"><sub><b>12-hour clock</b></sub></td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshots/light-widget.png" alt="Widget, light theme" width="49%">
  <img src="docs/screenshots/dark-widget.png" alt="Widget, dark theme" width="49%"><br>
  <img src="docs/screenshots/dark-widget-warning.png" alt="Widget, final seconds" width="49%">
  <img src="docs/screenshots/dark-widget-critical.png" alt="Widget, last three seconds" width="49%"><br>
  <img src="docs/screenshots/dark-widget-cancelled.png" alt="Widget, cancelled" width="49%">
  <img src="docs/screenshots/dark-widget-done.png" alt="Widget, action starting" width="49%"><br>
  <sub><b>Widget</b> — running, final seconds, cancelled, and starting</sub>
</p>

<p align="center">
  <img src="docs/screenshots/light-about.png" alt="About window with the Imperk logo, By NidusByte, and credits" width="60%">
</p>

## Download

Get the latest version from [**GitHub Releases**](https://github.com/NidusByte-Tech/imperk/releases/latest). Each release includes `SHA256SUMS.txt` so you can verify your download.

| Platform | Archive | After extracting |
| --- | --- | --- |
| Windows x64 | `Imperk-v2.2.0-windows-x64.zip` | Open `Imperk.exe` |
| Linux x64 | `Imperk-v2.2.0-linux-x64.tar.gz` | Run `./install.sh` to add Imperk to your applications menu, or run `./imperk` |
| macOS Apple Silicon (M1 and later) | `Imperk-v2.2.0-macos-apple-silicon.tar.gz` | Open `Imperk.app` |
| macOS Intel | `Imperk-v2.2.0-macos-intel.tar.gz` | Open `Imperk.app` |

**Homebrew (macOS).** This repository is also a Homebrew tap:

```sh
brew tap nidusbyte-tech/imperk https://github.com/NidusByte-Tech/imperk
brew install --cask imperk
```

Releases up to 1.2.0 were published as PC Closer, with `PC-Closer-v…` archives. From 2.0.0 on, each release also carries `PC-Closer-v…` archives with the same build, so PC Closer 1.2.0 can update itself to Imperk from Settings. To download Imperk yourself, pick an `Imperk-v…` archive.

- **Linux** builds target Ubuntu 24.04 and compatible distributions with the desktop graphics libraries installed. `install.sh` installs for your user only: the program in `~/.local/bin`, plus the icon and menu entry. It also removes the menu entry of an earlier PC Closer install.
- **macOS** builds are ad-hoc signed and not notarized, so Gatekeeper may block the first launch. Right-click the app and choose **Open**, or allow it in **System Settings → Privacy & Security**.
- **Development builds** are attached to each successful [Go desktop builds](https://github.com/NidusByte-Tech/imperk/actions/workflows/go-desktop.yml) run (GitHub sign-in required, kept for 30 days).

## Settings

Open **Settings** from the title bar. Changes apply at once, keep a running timer, and are remembered.

| Setting | Options | Default |
| --- | --- | --- |
| Appearance | Light or Dark | Light |
| Language | English or Türkçe | English |
| Time format | System, 24 h, or 12 h (AM/PM) | System |
| When a timer starts | Stay on the big screen or switch to the widget | Big screen |
| Start with the computer | On or off | Off |
| Updates | **Check now** or **Install**, and *Check automatically* | On |
| Warn before it runs | On or off | On |
| Force close open apps | On or off | Off |

**Updates.** Imperk looks for a new version when it opens and once a day while it runs; turn off *Check automatically* to stop this, and use **Check now** at any time. It reads the latest version from GitHub Releases and tells you once when a newer one is out. Nothing is downloaded until you click **Install**: Imperk then downloads the package for your system, checks it against the release's `SHA256SUMS.txt`, replaces itself (the whole `Imperk.app` on macOS), and restarts. Installing waits while a one-time timer runs; a repeating schedule continues after the restart. A copy updated from PC Closer renames itself on its first launch: `PC Closer.exe` becomes `Imperk.exe`, `PC Closer.app` becomes `Imperk.app`, and `pc-closer` becomes `imperk`, along with the Linux menu entry. Shortcuts you made to the old file need to be made again. If Imperk cannot write to its folder, for example under Program Files, Settings links to the download page instead.

**Start with the computer.** Imperk opens in the system tray when you sign in, which a repeating schedule needs to keep working after a restart. If the next run is less than 5 minutes away, it shows the countdown instead. The entry is yours alone and needs no administrator rights:

| Platform | Entry |
| --- | --- |
| Windows | `Imperk` under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` |
| macOS | `~/Library/LaunchAgents/com.nidusbyte.imperk.plist` |
| Linux | `~/.config/autostart/imperk.desktop` |

**Repeating schedules.** Imperk must be running, in the tray or in a window, for a schedule to run. If the computer was asleep at that time, the run is skipped and Imperk waits for the next one. Cancelling the timer ends the schedule.

**Force close open apps.** Apps can normally delay a shutdown or restart, for example to ask you to save a document. With this on, Imperk closes them without waiting, and unsaved work in them is lost. Sleep is not affected.

| Platform | Force close |
| --- | --- |
| Windows | Adds `/f` to `shutdown.exe`, closing running apps without warning them |
| Linux | Adds `-i` to `systemctl`, ignoring inhibitor locks held by apps |
| macOS | Not available: macOS always lets apps ask to save, and forcing past that needs administrator rights |

**Where things are saved.** Settings and logs stay in your user profile, not next to the program. The log file rolls over at 1 MB and the three most recent old logs are kept, so the folder stays small. On first launch Imperk copies the settings PC Closer saved, so an update keeps your choices.

| | Windows | macOS | Linux |
| --- | --- | --- | --- |
| Settings | `%APPDATA%\fyne\com.nidusbyte.imperk` | `~/Library/Preferences/fyne/com.nidusbyte.imperk` | `~/.config/fyne/com.nidusbyte.imperk` |
| Logs | `%LOCALAPPDATA%\Imperk\logs` | `~/Library/Logs/Imperk` | `~/.local/state/imperk/logs` |

## Power actions

When the countdown reaches zero, Imperk runs the selected action right away. Each action maps to a fixed, allowlisted command, and your operating system's permissions still apply.

| Action | Windows | Linux | macOS |
| --- | --- | --- | --- |
| Shut down | `shutdown.exe /s /t 0` | `systemctl poweroff` | `osascript` → System Events `shut down` |
| Restart | `shutdown.exe /r /t 0` | `systemctl reboot` | `osascript` → System Events `restart` |
| Sleep | `SetSuspendState` (Windows API), never hibernation | `systemctl suspend` | `osascript` → System Events `sleep` |

To try the app without touching your computer, start it in **dry-run mode**. Timers count down as usual, but the action is skipped and the app shows a notice:

```powershell
# Windows (PowerShell)
$env:IMPERK_DRY_RUN = "1"; & ".\Imperk.exe"
```

```sh
# Linux
IMPERK_DRY_RUN=1 ./imperk

# macOS
IMPERK_DRY_RUN=1 Imperk.app/Contents/MacOS/imperk
```

> [!IMPORTANT]
> Closing the app cancels any pending action, and a repeating schedule runs only while Imperk is open. Minimizing to the tray keeps the timer running.

## Build from source

**Requirements**

- Go 1.27 or newer
- The [Fyne prerequisites](https://docs.fyne.io/started/quick/) for your platform:
  - **Windows:** a C compiler such as MinGW-w64 on `PATH`
  - **macOS:** Xcode command-line tools
  - **Linux:** graphics headers, for example `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`

**Run and build**

```sh
git clone https://github.com/NidusByte-Tech/imperk.git
cd imperk

go run ./cmd/imperk                       # run from source
go build -o dist-go/ ./cmd/imperk         # build a binary into dist-go/
```

For a Windows executable that opens without a console window:

```powershell
go build -ldflags=-H=windowsgui -o dist-go/Imperk.exe ./cmd/imperk
```

To build a release archive, run `pwsh -File scripts/package-desktop.ps1` on the target OS. It writes the `Imperk-v…` archive and the legacy `PC-Closer-v…` one, and also needs `objdump` and `windres` on Windows, `tar` and `ldd` on Linux, or `tar` and the Xcode command-line tools on macOS.

**Tests**

```sh
go test ./...                 # native desktop toolchain
go test -tags ci ./...        # headless Fyne driver
go vet ./...
go test -race ./internal/timer ./internal/scheduler ./internal/power ./internal/update ./internal/clockfmt
```

Tests use fake power services and never shut down the machine. CI runs them and packages the app on all four platforms for every push.

**Icons and screenshots**

- The icons in `packaging/icons` and the marks in `assets/brand` come from the Imperk brand asset pack. After changing the icon or `packaging/VERSION`, run `scripts/windows-resource.ps1` to update the icon and version linked into the Windows executable.
- The README images are generated from the app itself. This renders every screen and animation and writes the finished images, GIFs included, to `docs/screenshots`:

  ```sh
  go test -tags screenshots -run TestScreenshots -timeout 20m ./internal/ui
  ```

## Architecture

```text
cmd/imperk             Entry point: creates the Procyon application; Windows icon and version resource
internal/bootstrap     Procyon runner that owns the Fyne event loop and app lifecycle; moves PC Closer settings
internal/timer         Timer state machine: single source of truth, repeats, snooze, final warning, at-most-once execution
internal/scheduler     Chrono adapter with exact-deadline precision and cancellation
internal/power         Allowlisted native power commands and force close, behind build constraints
internal/instance      Lock that keeps a single copy running
internal/autostart     Opens Imperk at sign-in, per platform
internal/update        GitHub Releases update check and verified in-app install
internal/clockfmt      Reads whether the system uses a 12- or 24-hour clock
internal/logging       Logy-backed logger that writes rotating log files to the user's log folder
internal/ui            Fyne views, widget, time fields, Settings, About, themes, effects, translations
packaging              Version number, icons, and per-platform packaging files
assets                 Imperk marks, line icons, and the embedded Space Grotesk and Manrope fonts
Casks                  Homebrew cask, updated by each release
third_party            Patched copy of a dependency, used through go.mod (see third_party/README.md)
scripts                Release packaging, package manager manifests, and the Windows icon resource
```

Imperk is written in Go. The only other code is platform glue: PowerShell scripts for packaging and the Windows resource, and shell scripts that install the Linux build and write the Homebrew and winget files.

1. **Procyon** starts the application and registers a singleton runner. Its blocking `Run` method owns the Fyne main loop, and `Dispose` cancels everything cleanly on exit.
2. The **timer engine** holds one immutable scheduled action with an absolute deadline. Each schedule gets a new generation, so stale callbacks are rejected and an action runs at most once.
3. **Chrono** schedules the one-shot deadline. The adapter corrects Chrono's whole-second truncation so the action fires at the exact deadline, and one cancellation handle stops both timers.
4. **Logy** records lifecycle events. Power actions go through a typed, allowlisted service; tests use fakes, and `IMPERK_DRY_RUN=1` skips the action.
5. The **interface** draws everything with Fyne canvas objects: flat monochrome surfaces and animations that run through one motion driver, so the screenshot generator can record them frame by frame.

## Acknowledgements

Imperk would not exist in its current form without the open-source work of [**@codnect**](https://github.com/codnect). Huge thanks to the Codnect team and contributors for a clean, well-designed Go ecosystem. It made my first Go application a genuinely enjoyable experience.

| Component | Role in Imperk | License |
| --- | --- | --- |
| [**Procyon**](https://github.com/codnect/procyon) by [@codnect](https://github.com/codnect) (`go.codnect.io/procyon`) | Application framework: component registration, lifecycle, and clean shutdown | Apache 2.0 |
| [**Chrono**](https://github.com/codnect/chrono) by [@codnect](https://github.com/codnect) (`codnect.io/chrono`) | Task scheduler for the one-shot power action deadline | MIT |
| [**Logy**](https://github.com/codnect/logy) by [@codnect](https://github.com/codnect) (`go.codnect.io/logy`) | Structured logging with rotating log files. Procyon still bundles Logy 1.0.2 (MIT) for its own messages. | Apache 2.0 |
| [**Tag**](https://github.com/codnect/tag) by [@codnect](https://github.com/codnect) (`codnect.io/tag`) | Declarative struct tag parsing, used through the Codnect stack | Apache 2.0 |

Thanks also to:

- [**Fyne**](https://fyne.io/) ([@fyne-io](https://github.com/fyne-io)) — the cross-platform GUI toolkit behind every window, widget, and tray menu (BSD 3-Clause).
- [**Space Grotesk**](https://fonts.google.com/specimen/Space+Grotesk) by Florian Karsten — the interface typeface, embedded as static Medium and SemiBold instances (SIL Open Font License 1.1).
- [**Manrope**](https://fonts.google.com/specimen/Manrope) by Mikhail Sharanda — the countdown and times, embedded as a static SemiBold instance (SIL Open Font License 1.1).
- The **Go team**, for a language and toolchain that make native, single-binary desktop apps this approachable.

Font license notices are in [`assets/fonts`](assets/fonts).

## Release history

| Version | Highlights |
| --- | --- |
| **2.2.0** | On Windows the widget no longer takes a place in the taskbar; the tray icon stands for it, and the full view brings the taskbar button back. |
| **2.1.0** | Repeating schedules, start with the computer, warnings before the action, snooze, preset delays, and a single running copy. Sleep on Windows no longer hibernates. Licensed under GPL-3.0, and the repository is now `NidusByte-Tech/imperk`. |
| **2.0.1** | A copy updated from PC Closer renames itself to Imperk on first launch, so Windows shows the Imperk name and icon instead of `PC Closer.exe` with the old icon. On macOS the bundle becomes `Imperk.app`; on Linux the program becomes `imperk` and the menu entry moves with it. |
| **2.0.0** | PC Closer is now **Imperk**, a NidusByte brand. New monochrome design from the brand guidelines: Obsidian, Onyx, Silver, and white with no gradients or shadows, the Imperk emblem and wordmark, Space Grotesk and Manrope, fixed-width countdown digits, and a tray icon that follows the taskbar theme. The repository was renamed to `imperk`. Settings carry over from PC Closer, and PC Closer 1.2.0 can update itself to Imperk. |
| **1.2.0** | Updates install from Settings: the package is downloaded, checked against its SHA-256 sum, and the app restarts into it. Update checks are on by default, run daily while the app is open, and no longer hit GitHub's API limit. The mouse wheel steps the time fields, the digits roll to each new value, and the delay's hours stop at 23. PC Closer no longer leaves an empty `logy.log` in the folder it starts from. |
| **1.1.9** | The widget opens at the top centre of the screen and can be dragged from anywhere but its buttons; the full view returns to the centre. Windows can now be moved on macOS and Linux too. Settings and About no longer leave empty space at the bottom. |
| **1.1.8** | Moves to the rewritten Logy (`go.codnect.io/logy`): log files now rotate at 1 MB and keep three backups. Requires Go 1.27 to build. No visible changes in the app. |
| **1.1.7** | New design: light and dark themes with gradients and translucent cards, the Allo typeface, and a new app icon. Typed time entry, 12- and 24-hour clocks, Turkish, Settings (updates, force close, widget on start), animated cancel and finish states, logs in the user's folder, and clearer archive names. |
| **1.0.0** | Full rewrite in Go with Fyne and Codnect: one native binary per platform. |
| Tauri | The first version, built with Tauri, Rust, React, and TypeScript. Its source is no longer in the repository but stays in the git history; see the [original README](https://github.com/NidusByte-Tech/imperk/blob/c64c83347f7fe832bcb5e3f5dc983c390a2d9cd8/README.md). |

## Support

If Imperk is useful to you, you can support it on [**Buy Me a Coffee**](https://buymeacoffee.com/berksemerci). Bug reports and ideas are welcome in [Issues](https://github.com/NidusByte-Tech/imperk/issues); see [CONTRIBUTING.md](CONTRIBUTING.md) for code and [SECURITY.md](SECURITY.md) for security problems.

## License

Copyright © 2026 Berk Semerci.

Imperk is free software under the [GNU General Public License, version 3](LICENSE) (`GPL-3.0-only`). You may use, study, share, and change it. If you distribute it or a modified version, you must do so under the same license and make the source code available. It comes with no warranty.

Bundled fonts and third-party dependencies keep their own licenses, listed in [Acknowledgements](#acknowledgements). The Imperk and NidusByte names and logos identify this project; the license does not grant trademark rights to them.

<div align="center">
<br>
<sub>Imperk By NidusByte · Made with Go by <a href="https://github.com/berksemerci">Berk Semerci</a> · Powered by <a href="https://github.com/codnect">Codnect</a> and <a href="https://fyne.io/">Fyne</a></sub>
</div>
