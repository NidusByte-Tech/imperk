cask "imperk" do
  arch arm: "apple-silicon", intel: "intel"

  version "2.2.0"
  sha256 arm:   "6d4fb1af4632a74b4571bf9d87cd09e11cf649fc4b2411ded74b54c8b8dd81ce",
         intel: "9e92c131b01257bc844269e298539a1c50c090992ac4b63e03e54bce3ee9fd09"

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
