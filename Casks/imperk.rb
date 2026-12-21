cask "imperk" do
  arch arm: "apple-silicon", intel: "intel"

  version "2.0.1"
  sha256 arm:   "d4e23f6da22da07fe7ba6d1576ac0f706d47dced170aeef5b0ef063fb5a8c136",
         intel: "fa76122c7bf733bc8fdf07e046ef7d6e2b9b13dfbccd7257cdde2b177afce56f"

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
