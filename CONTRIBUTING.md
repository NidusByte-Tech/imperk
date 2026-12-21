# Contributing to Imperk

Bug reports, ideas, translations, and code are welcome.

## Reporting bugs and ideas

Open an [issue](https://github.com/NidusByte-Tech/imperk/issues/new/choose). For a security problem, follow [SECURITY.md](SECURITY.md) instead.

## Setting up

You need Go 1.27 or later and a C compiler; the README lists the [packages for each system](README.md#build-from-source).

**Always test in dry-run mode.** Without it, a timer that reaches zero really turns your computer off.

```powershell
# Windows (PowerShell)
$env:IMPERK_DRY_RUN = "1"; go run ./cmd/imperk
```

```sh
# Linux and macOS
IMPERK_DRY_RUN=1 go run ./cmd/imperk
```

## Making a change

1. For anything larger than a small fix, open an issue first so we can agree on the approach.
2. Branch from `main` and keep the change to one topic.
3. Add or update tests. Tests must never run a real power action.
4. Run the checks CI runs:

   ```sh
   gofmt -l .
   go vet ./...
   go test ./...
   ```

5. If the interface changed, render the README images again and commit the ones your change affects:

   ```sh
   go test -tags screenshots -run TestScreenshots ./internal/ui
   ```

6. Open a pull request that says what changed and how you tested it.

### Guidelines

- Every text in the interface needs an English and a Turkish version, in `internal/ui/i18n.go`.
- The name is written **Imperk**, and the attribution **By NidusByte**.
- The interface is monochrome: Obsidian, Onyx, Silver, and white, without gradients or shadows.
- Power commands stay fixed and allowlisted. Never build one from user input.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/), such as `fix: keep the widget on screen`.

## License

Imperk is licensed under [GPL-3.0-only](LICENSE). By contributing, you agree that your contribution is licensed under the same terms.

## Publishing a release

For maintainers:

1. Set the new version in `packaging/VERSION`, the README badge, the download table, and the release history.
2. Write the notes in `packaging/RELEASE_NOTES.md`; the first line must be `## Imperk vX.Y.Z`.
3. On Windows, run `scripts/windows-resource.ps1` to put the version in the program's properties.
4. Commit, push, and wait for CI to pass.
5. Push the tag: `git tag vX.Y.Z && git push origin vX.Y.Z`.

CI then builds all platforms, publishes the release with its checksums, and updates the Homebrew cask and the winget manifests on `main`. To update winget itself, submit `packaging/winget` to [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs).
