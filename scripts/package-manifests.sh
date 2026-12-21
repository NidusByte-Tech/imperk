#!/usr/bin/env bash
# Writes the Homebrew cask and the winget manifests for a published release.
# Usage: scripts/package-manifests.sh <version> <SHA256SUMS.txt>
set -euo pipefail
version=${1:?version} sums=${2:?checksum file}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Invalid version: $version" >&2; exit 1; }
sums=$(realpath "$sums")
cd "$(dirname "$0")/.."

sum() {
  local value
  value=$(awk -v file="Imperk-v$version-$1" '$2 == file { print $1 }' "$sums")
  [[ $value =~ ^[0-9a-f]{64}$ ]] || { echo "No checksum for Imperk-v$version-$1" >&2; exit 1; }
  echo "$value"
}
arm=$(sum macos-apple-silicon.tar.gz)
intel=$(sum macos-intel.tar.gz)
windows=$(sum windows-x64.zip)
releases=https://github.com/NidusByte-Tech/imperk/releases

mkdir -p Casks packaging/winget
cat > Casks/imperk.rb <<EOF
cask "imperk" do
  arch arm: "apple-silicon", intel: "intel"

  version "$version"
  sha256 arm:   "$arm",
         intel: "$intel"

  url "$releases/download/v#{version}/Imperk-v#{version}-macos-#{arch}.tar.gz"
  name "Imperk"
  desc "Timer that shuts down, restarts, or sleeps the computer"
  homepage "https://github.com/NidusByte-Tech/imperk"

  auto_updates true

  app "Imperk-v#{version}-macos-#{arch}/Imperk.app"

  uninstall quit:      "com.nidusbyte.imperk",
            launchctl: "com.nidusbyte.imperk",
            delete:    "~/Library/LaunchAgents/com.nidusbyte.imperk.plist"

  zap trash: [
    "~/Library/Logs/Imperk",
    "~/Library/Preferences/fyne/com.nidusbyte.imperk",
  ]

  caveats <<~EOS
    Imperk is not notarized by Apple, so macOS may block its first launch.
    To allow it, open System Settings > Privacy & Security and choose Open Anyway.
  EOS
end
EOF

id=NidusByte.Imperk
manifest() { # type, then the body on stdin
  { echo "# yaml-language-server: \$schema=https://aka.ms/winget-manifest.$1.1.28.0.schema.json"
    echo "PackageIdentifier: $id"
    echo "PackageVersion: $version"
    cat
    echo "ManifestType: $1"
    echo "ManifestVersion: 1.28.0"; }
}
manifest version > "packaging/winget/$id.yaml" <<EOF
DefaultLocale: en-US
EOF
manifest installer > "packaging/winget/$id.installer.yaml" <<EOF
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
- RelativeFilePath: Imperk-v$version-windows-x64\\Imperk.exe
  PortableCommandAlias: imperk
Installers:
- Architecture: x64
  InstallerUrl: $releases/download/v$version/Imperk-v$version-windows-x64.zip
  InstallerSha256: ${windows^^}
EOF
manifest defaultLocale > "packaging/winget/$id.locale.en-US.yaml" <<EOF
PackageLocale: en-US
Publisher: NidusByte
PublisherUrl: https://github.com/NidusByte-Tech
PublisherSupportUrl: https://github.com/NidusByte-Tech/imperk/issues
PackageName: Imperk
PackageUrl: https://github.com/NidusByte-Tech/imperk
License: GPL-3.0-only
LicenseUrl: https://github.com/NidusByte-Tech/imperk/blob/main/LICENSE
ShortDescription: A small desktop timer that shuts down, restarts, or sleeps the computer.
Tags:
- power
- shutdown
- sleep
- timer
ReleaseNotesUrl: $releases/tag/v$version
EOF
