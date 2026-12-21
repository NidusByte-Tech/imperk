cask "imperk" do
  arch arm: "apple-silicon", intel: "intel"

  version "2.1.0"
  sha256 arm:   "6aedcafa321a3e0bca02c2ae8d39099aaf41a12c5c6cb9fdeb60b9044ef2b61b",
         intel: "fe7e5e974a071937d9e3569c9cd1cd7be25d91a5248c13ee68aab04ec0164694"

  url "https://github.com/NidusByte-Tech/imperk/releases/download/v#{version}/Imperk-v#{version}-macos-#{arch}.tar.gz"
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
