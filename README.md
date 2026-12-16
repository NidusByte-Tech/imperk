<div align="center">

<img src="packaging/icons/pc-closer.png" alt="PC Closer icon" width="104" height="104">

# PC Closer

**Schedule a shutdown, restart, or sleep — then forget about it.**

A small, native desktop timer for Windows, Linux, and macOS, written in Go.

[![Go desktop builds](https://github.com/berksemerci/pc-closer/actions/workflows/go-desktop.yml/badge.svg)](https://github.com/berksemerci/pc-closer/actions/workflows/go-desktop.yml)
[![Latest release](https://img.shields.io/github/v/release/berksemerci/pc-closer?label=release&color=2563eb)](https://github.com/berksemerci/pc-closer/releases/latest)
![Version](https://img.shields.io/badge/version-1.2.0-0d9488)
![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)
![Fyne](https://img.shields.io/badge/UI-Fyne%20v2.8-5c6bc0)
![Built with Codnect](https://img.shields.io/badge/built%20with-Codnect-111827)
![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20Linux%20%7C%20macOS-555)

[Download](#download) · [See it in action](#see-it-in-action) · [Features](#features) · [Settings](#settings) · [Build from source](#build-from-source) · [Acknowledgements](#acknowledgements)

<br>

<img src="docs/screenshots/hero.png" alt="PC Closer in the light theme with the dark countdown and the compact widget" width="860">

</div>

---

## About

PC Closer turns your computer off, restarts it, or puts it to sleep when you choose. Pick an action, set a delay or a clock time, and watch the countdown in a clean window or a slim always-on-top widget. Minimize it to the system tray and it keeps working in the background.

> [!NOTE]
> **PC Closer is my first application developed with Go.** It began as a Tauri app (Rust, React, and TypeScript) and was rewritten in Go, with [Fyne](https://fyne.io/) for the interface and the [Codnect](https://github.com/codnect) ecosystem for the application runtime, scheduling, and logging.

## See it in action

<table>
  <tr>
    <td width="60%"><img src="docs/screenshots/anim-start-cancel.gif" alt="Scheduling a restart, then cancelling it: red spreads from the button and the window returns to scheduling"></td>
    <td width="40%"><img src="docs/screenshots/anim-widget-finish.gif" alt="The widget's last 12 seconds: a yellow sweep, a red sweep for the last three seconds, then a gray Shutting down screen"><br><br><img src="docs/screenshots/anim-widget-cancel.gif" alt="Cancelling from the widget: red spreads from the stop button and the time folds away"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Schedule and cancel</b> — the view slides to the countdown; cancelling turns the window red and says what was cancelled</sub></td>
    <td align="center"><sub><b>Widget</b> — a sweep marks each of the last seconds; cancelling folds the time away</sub></td>
  </tr>
  <tr>
    <td colspan="2"><img src="docs/screenshots/anim-finish.gif" alt="The main window's last 12 seconds: the ring turns yellow, then red, and the window fades to gray with Shutting down"></td>
  </tr>
  <tr>
    <td colspan="2" align="center"><sub><b>Final seconds</b> — the ring turns yellow for the last 10 seconds and red for the last 3, then the window fades to gray while the action starts</sub></td>
  </tr>
</table>

## Features

**Scheduling**

- Shut down, restart, or sleep.
- Run the action after a delay, or at a local clock time that rolls over to tomorrow if it has passed.
- Type the hours, minutes, and seconds, or step them with − and +, the mouse wheel, or the Up and Down arrows; the digits roll to each new value.
- See when the action will run before you start (“Runs around Tue, Dec 1 · 22:00”).

**Countdown**

- A progress ring with large, fixed-width digits and the exact scheduled time.
- The ring turns yellow for the last 10 seconds and red for the last 3. You can cancel until the end.
- Cancelling turns the window red, names the cancelled action, and returns you to scheduling.
- When the time is up, the window fades to gray and shows “Shutting down…”, “Restarting…”, or “Going to sleep…”.

**Widget and tray**

- A 350 × 52 always-on-top widget with the countdown, a progress bar, and cancel, expand, minimize, and close buttons. It opens at the top centre of the screen and can be dragged anywhere; the full view returns to the centre.
- In the final seconds a fill sweeps across the widget each second, yellow and then red.
- Optionally switch to the widget as soon as a timer starts.
- Minimize to the system tray and the timer keeps running.

**Personal**

- Light and dark themes with a soft gradient backdrop and translucent cards. Light is the default.
- English and Turkish, including dates and messages.
- 12- or 24-hour clock: follows your system, or choose one.
- Settings and logs live in your user profile, so moving the program keeps them.

**Safe and offline**

- Only fixed, allowlisted system commands run. Closing the app cancels any pending action.
- A dry-run mode lets you try everything without touching your computer.
- The only network access is the update check, which you can turn off. No HTTP listener.
- Native builds for Windows x64, Linux x64, macOS Apple Silicon, and macOS Intel, each with the app icon.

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
    <td width="50%"><img src="docs/screenshots/light-warning.png" alt="Final seconds with a yellow ring"></td>
    <td width="50%"><img src="docs/screenshots/light-cancelled.png" alt="Restart cancelled screen"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Final warning</b></sub></td>
    <td align="center"><sub><b>Cancelled</b></sub></td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/light-done.png" alt="Gray screen with Shutting down"></td>
    <td><img src="docs/screenshots/light-clock.png" alt="Scheduling at a clock time"></td>
  </tr>
  <tr>
    <td align="center"><sub><b>Action starting</b></sub></td>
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
  <img src="docs/screenshots/dark-widget-warning.png" alt="Widget, yellow final seconds" width="49%">
  <img src="docs/screenshots/dark-widget-critical.png" alt="Widget, red final seconds" width="49%"><br>
  <img src="docs/screenshots/dark-widget-cancelled.png" alt="Widget, cancelled" width="49%">
  <img src="docs/screenshots/dark-widget-done.png" alt="Widget, action starting" width="49%"><br>
  <sub><b>Widget</b> — running, final seconds, cancelled, and starting</sub>
</p>

<p align="center">
  <img src="docs/screenshots/light-about.png" alt="About window with Codnect and Allo credits" width="60%">
</p>

## Download

Get the latest version from [**GitHub Releases**](https://github.com/berksemerci/pc-closer/releases/latest). Each release includes `SHA256SUMS.txt` so you can verify your download.

| Platform | Archive | After extracting |
| --- | --- | --- |
| Windows x64 | `PC-Closer-v1.2.0-windows-x64.zip` | Open `PC Closer.exe` |
| Linux x64 | `PC-Closer-v1.2.0-linux-x64.tar.gz` | Run `./install.sh` to add PC Closer to your applications menu, or run `./pc-closer` |
| macOS Apple Silicon (M1 and later) | `PC-Closer-v1.2.0-macos-apple-silicon.tar.gz` | Open `PC Closer.app` |
| macOS Intel | `PC-Closer-v1.2.0-macos-intel.tar.gz` | Open `PC Closer.app` |

- **Linux** builds target Ubuntu 24.04 and compatible distributions with the desktop graphics libraries installed. `install.sh` installs for your user only: the program in `~/.local/bin`, plus the icon and menu entry.
- **macOS** builds are ad-hoc signed and not notarized, so Gatekeeper may block the first launch. Right-click the app and choose **Open**, or allow it in **System Settings → Privacy & Security**.
- **Development builds** are attached to each successful [Go desktop builds](https://github.com/berksemerci/pc-closer/actions/workflows/go-desktop.yml) run (GitHub sign-in required, kept for 30 days).

## Settings

Open **Settings** from the title bar. Changes apply at once, keep a running timer, and are remembered.

| Setting | Options | Default |
| --- | --- | --- |
| Appearance | Light or Dark | Light |
| Language | English or Türkçe | English |
| Time format | System, 24 h, or 12 h (AM/PM) | System |
| When a timer starts | Stay on the big screen or switch to the widget | Big screen |
| Updates | **Check now** or **Install**, and *Check automatically* | On |
| Force close open apps | On or off | Off |

**Updates.** PC Closer looks for a new version when it opens and once a day while it runs; turn off *Check automatically* to stop this, and use **Check now** at any time. It reads the latest version from GitHub Releases and tells you once when a newer one is out. Nothing is downloaded until you click **Install**: PC Closer then downloads the package for your system, checks it against the release's `SHA256SUMS.txt`, replaces itself (the whole `PC Closer.app` on macOS), and restarts. Installing waits while a timer runs. If PC Closer cannot write to its folder, for example under Program Files, Settings links to the download page instead.

**Force close open apps.** Apps can normally delay a shutdown or restart, for example to ask you to save a document. With this on, PC Closer closes them without waiting, and unsaved work in them is lost. Sleep is not affected.

| Platform | Force close |
| --- | --- |
| Windows | Adds `/f` to `shutdown.exe`, closing running apps without warning them |
| Linux | Adds `-i` to `systemctl`, ignoring inhibitor locks held by apps |
| macOS | Not available: macOS always lets apps ask to save, and forcing past that needs administrator rights |

**Where things are saved.** Settings and logs stay in your user profile, not next to the program. The log file rolls over at 1 MB and the three most recent old logs are kept, so the folder stays small.

| | Windows | macOS | Linux |
| --- | --- | --- | --- |
| Settings | `%APPDATA%\fyne\com.pccloser.timer` | `~/Library/Preferences/fyne/com.pccloser.timer` | `~/.config/fyne/com.pccloser.timer` |
| Logs | `%LOCALAPPDATA%\PC Closer\logs` | `~/Library/Logs/PC Closer` | `~/.local/state/pc-closer/logs` |

## Power actions

When the countdown reaches zero, PC Closer runs the selected action right away. Each action maps to a fixed, allowlisted command, and your operating system's permissions still apply.

| Action | Windows | Linux | macOS |
| --- | --- | --- | --- |
| Shut down | `shutdown.exe /s /t 0` | `systemctl poweroff` | `osascript` → System Events `shut down` |
| Restart | `shutdown.exe /r /t 0` | `systemctl reboot` | `osascript` → System Events `restart` |
| Sleep | `rundll32.exe powrprof.dll,SetSuspendState` | `systemctl suspend` | `osascript` → System Events `sleep` |

To try the app without touching your computer, start it in **dry-run mode**. Timers count down as usual, but the action is skipped and the app shows a notice:

```powershell
# Windows (PowerShell)
$env:PC_CLOSER_DRY_RUN = "1"; & ".\PC Closer.exe"
```

```sh
# Linux
PC_CLOSER_DRY_RUN=1 ./pc-closer

# macOS
PC_CLOSER_DRY_RUN=1 "PC Closer.app/Contents/MacOS/pc-closer"
```

> [!IMPORTANT]
> Closing the app cancels any pending action. Minimizing to the tray keeps the timer running.

## Build from source

**Requirements**

- Go 1.27 or newer
- The [Fyne prerequisites](https://docs.fyne.io/started/quick/) for your platform:
  - **Windows:** a C compiler such as MinGW-w64 on `PATH`
  - **macOS:** Xcode command-line tools
  - **Linux:** graphics headers, for example `libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`

**Run and build**

```sh
git clone https://github.com/berksemerci/pc-closer.git
cd pc-closer

go run ./cmd/pc-closer                       # run from source
go build -o dist-go/ ./cmd/pc-closer         # build a binary into dist-go/
```

For a Windows executable that opens without a console window:

```powershell
go build -ldflags=-H=windowsgui -o dist-go/pc-closer.exe ./cmd/pc-closer
```

To build a release archive, run `pwsh -File scripts/package-desktop.ps1` on the target OS. It also needs `objdump` and `windres` on Windows, `tar` and `ldd` on Linux, or `tar` and the Xcode command-line tools on macOS.

**Tests**

```sh
go test ./...                 # native desktop toolchain
go test -tags ci ./...        # headless Fyne driver
go vet ./...
go test -race ./internal/timer ./internal/scheduler ./internal/power ./internal/update ./internal/clockfmt
```

Tests use fake power services and never shut down the machine. CI runs them and packages the app on all four platforms for every push.

**App icon and screenshots**

- `go run ./tools/mkicon` draws the app icon and writes the `.ico`, `.icns`, and `.png` files in `packaging/icons`, plus the in-app logo. After changing the icon or `packaging/VERSION`, run `scripts/windows-resource.ps1` to update the icon and version linked into the Windows executable.
- The README images are generated from the app itself. This renders every screen and animation and writes the finished images, GIFs included, to `docs/screenshots`:

  ```sh
  go test -tags screenshots -run TestScreenshots -timeout 20m ./internal/ui
  ```

## Architecture

```text
cmd/pc-closer          Entry point: creates the Procyon application; Windows icon and version resource
internal/bootstrap     Procyon runner that owns the Fyne event loop and app lifecycle
internal/timer         Timer state machine: single source of truth, final warning, at-most-once execution
internal/scheduler     Chrono adapter with exact-deadline precision and cancellation
internal/power         Allowlisted native power commands and force close, behind build constraints
internal/update        GitHub Releases update check and verified in-app install
internal/clockfmt      Reads whether the system uses a 12- or 24-hour clock
internal/logging       Logy-backed logger that writes rotating log files to the user's log folder
internal/ui            Fyne views, widget, time fields, Settings, About, themes, effects, translations
packaging              Version number, icons, and per-platform packaging files
assets                 In-app logo, line icons, and the embedded Allo and Geist Mono fonts
tools/mkicon           Draws the app icon in every format
third_party            Patched copy of a dependency, used through go.mod (see third_party/README.md)
scripts                Release packaging and the Windows icon resource
```

PC Closer is written in Go. The only other code is platform glue: PowerShell scripts for packaging and the Windows resource, and a shell script that installs the Linux build.

1. **Procyon** starts the application and registers a singleton runner. Its blocking `Run` method owns the Fyne main loop, and `Dispose` cancels everything cleanly on exit.
2. The **timer engine** holds one immutable scheduled action with an absolute deadline. Each schedule gets a new generation, so stale callbacks are rejected and an action runs at most once.
3. **Chrono** schedules the one-shot deadline. The adapter corrects Chrono's whole-second truncation so the action fires at the exact deadline, and one cancellation handle stops both timers.
4. **Logy** records lifecycle events. Power actions go through a typed, allowlisted service; tests use fakes, and `PC_CLOSER_DRY_RUN=1` skips the action.
5. The **interface** draws everything with Fyne canvas objects: gradients, translucent cards, and animations that run through one motion driver, so the screenshot generator can record them frame by frame.

## Acknowledgements

PC Closer would not exist in its current form without the open-source work of [**@codnect**](https://github.com/codnect). Huge thanks to the Codnect team and contributors for a clean, well-designed Go ecosystem. It made my first Go application a genuinely enjoyable experience.

| Component | Role in PC Closer | License |
| --- | --- | --- |
| [**Procyon**](https://github.com/codnect/procyon) by [@codnect](https://github.com/codnect) (`go.codnect.io/procyon`) | Application framework: component registration, lifecycle, and clean shutdown | Apache 2.0 |
| [**Chrono**](https://github.com/codnect/chrono) by [@codnect](https://github.com/codnect) (`codnect.io/chrono`) | Task scheduler for the one-shot power action deadline | MIT |
| [**Logy**](https://github.com/codnect/logy) by [@codnect](https://github.com/codnect) (`go.codnect.io/logy`) | Structured logging with rotating log files. Procyon still bundles Logy 1.0.2 (MIT) for its own messages. | Apache 2.0 |
| [**Tag**](https://github.com/codnect/tag) by [@codnect](https://github.com/codnect) (`codnect.io/tag`) | Declarative struct tag parsing, used through the Codnect stack | Apache 2.0 |

Thanks also to:

- [**Fyne**](https://fyne.io/) ([@fyne-io](https://github.com/fyne-io)) — the cross-platform GUI toolkit behind every window, widget, and tray menu (BSD 3-Clause).
- [**Allo**](https://allo.joshpuckett.me/) by [Josh Puckett](https://github.com/joshpuckett/allo) — the interface typeface, built on Inter. PC Closer embeds static Regular and SemiBold instances at roundness 40 (SIL Open Font License 1.1).
- [**Geist Mono**](https://github.com/vercel/geist-font) by Vercel — the countdown digits (SIL Open Font License 1.1).
- The **Go team**, for a language and toolchain that make native, single-binary desktop apps this approachable.

Font license notices are in [`assets/fonts`](assets/fonts).

## Release history

| Version | Highlights |
| --- | --- |
| **1.2.0** | Updates install from Settings: the package is downloaded, checked against its SHA-256 sum, and the app restarts into it. Update checks are on by default, run daily while the app is open, and no longer hit GitHub's API limit. The mouse wheel steps the time fields, the digits roll to each new value, and the delay's hours stop at 23. PC Closer no longer leaves an empty `logy.log` in the folder it starts from. |
| **1.1.9** | The widget opens at the top centre of the screen and can be dragged from anywhere but its buttons; the full view returns to the centre. Windows can now be moved on macOS and Linux too. Settings and About no longer leave empty space at the bottom. |
| **1.1.8** | Moves to the rewritten Logy (`go.codnect.io/logy`): log files now rotate at 1 MB and keep three backups. Requires Go 1.27 to build. No visible changes in the app. |
| **1.1.7** | New design: light and dark themes with gradients and translucent cards, the Allo typeface, and a new app icon. Typed time entry, 12- and 24-hour clocks, Turkish, Settings (updates, force close, widget on start), animated cancel and finish states, logs in the user's folder, and clearer archive names. |
| **1.0.0** | Full rewrite in Go with Fyne and Codnect: one native binary per platform. |
| Tauri | The first version, built with Tauri, Rust, React, and TypeScript. Its source is no longer in the repository but stays in the git history; see the [original README](https://github.com/berksemerci/pc-closer/blob/c64c83347f7fe832bcb5e3f5dc983c390a2d9cd8/README.md). |

## Support

If PC Closer is useful to you, you can support it on [**Buy Me a Coffee**](https://buymeacoffee.com/berksemerci). Bug reports and ideas are welcome in [Issues](https://github.com/berksemerci/pc-closer/issues).

## License

No project license has been published yet, so all rights are reserved by the author. Bundled fonts and third-party dependencies are distributed under their own licenses, listed in [Acknowledgements](#acknowledgements).

<div align="center">
<br>
<sub>Made with Go by <a href="https://github.com/berksemerci">Berk Semerci</a> · Powered by <a href="https://github.com/codnect">Codnect</a> and <a href="https://fyne.io/">Fyne</a></sub>
</div>
