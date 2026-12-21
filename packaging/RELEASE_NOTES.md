## Imperk v2.1.0

Repeating schedules, snooze, and warnings before the action. Imperk is now free software under the GPL.

### New

- **Repeating schedules.** At a clock time, choose *Every day* or *Weekdays*. Imperk saves the schedule and continues it the next time it opens. *Skip this run* passes over one day, and cancelling the timer ends the schedule. If the computer sleeps through the time, that run is skipped, so it does not turn off right after waking.
- **Start with the computer.** A new option in Settings opens Imperk in the system tray when you sign in.
- **Warnings.** A notification 5 minutes and 1 minute before the action. You can turn them off in Settings.
- **Snooze.** *+10 min* moves the action ten minutes later, in the full view and in the widget.
- **Preset delays.** 15 min, 30 min, 1 h, and 2 h, one click each.
- **One copy at a time.** Opening Imperk again shows the copy that is already running.

### Fixed

- **Sleep on Windows** no longer hibernates the computer when hibernation is turned on.
- **Update checks** use the project's new address, `NidusByte-Tech/imperk`, and no longer depend on GitHub's limited API.

### License

Imperk is now licensed under the [GNU General Public License, version 3](https://github.com/NidusByte-Tech/imperk/blob/main/LICENSE).

### Downloads

Pick the `Imperk-…` archive for your system. The `PC-Closer-…` archives hold the same build and let PC Closer 1.2.0 update itself. `SHA256SUMS.txt` lists the checksums.
