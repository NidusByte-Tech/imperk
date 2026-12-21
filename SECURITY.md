# Security policy

## Supported versions

Only the [latest release](https://github.com/NidusByte-Tech/imperk/releases/latest) gets security fixes. Imperk can update itself from **Settings → Updates**.

## Reporting a vulnerability

Please do not open a public issue for a security problem. Use [**Report a vulnerability**](https://github.com/NidusByte-Tech/imperk/security/advisories/new) on the Security tab instead; only the maintainers can see it.

Include:

- the Imperk version (Settings → Updates) and your operating system,
- the steps to reproduce the problem,
- what an attacker could do with it.

The maintainers will reply in the report, and will credit you in the release notes unless you prefer otherwise.

## What is in scope

- Running a power action the user did not schedule, or running any other command
- The updater: replacing the program with a file that does not match the release's checksums
- Files Imperk writes: settings, logs, the sign-in entry, and the lock file

The release archives are not signed with a paid certificate, so warnings from Windows SmartScreen and macOS Gatekeeper are expected. Check a download against `SHA256SUMS.txt`.
