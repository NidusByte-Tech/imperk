# Patched dependencies

`go.mod` replaces these modules with the copies here. Each copy is the
upstream release without its tests, plus the change described below. Drop the
`replace` line and the folder once upstream ships the fix.

| Module | Upstream | Change |
| --- | --- | --- |
| `codnect.io/logy` | v1.0.2 (used by Procyon) | `file.go`: create the log file only when file logging is on. Upstream created an empty `logy.log` in the working directory at every start. |
