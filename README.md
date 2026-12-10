# stranger-core

Automated CI builder for **Stranger**'s proxy core (`MetaCubeX/mihomo`):

- **macOS**: `mihomo-darwin-arm64.tar.gz`, `mihomo-darwin-amd64.tar.gz`
- **iOS (`NEPacketTunnelProvider`)**: `LibMihomo.xcframework.zip` (arm64 device + arm64/x86_64 simulator, built with `-tags with_gvisor` and 36 MB Go memory limit for iOS's 50 MB PacketTunnel ceiling)

## Automatic Sync & Triggering

- **Daily auto-sync**: Runs automatically every day at `04:00 UTC` (`12:00 CST`), checks `MetaCubeX/mihomo` latest release, and builds & publishes a new Release whenever a newer version is available (skips if already built).
- **Manual trigger**: Run **Build Stranger Core** via GitHub Actions `workflow_dispatch` (leave version as `latest` or pin e.g. `v1.19.34`, with optional `force` rebuild).
- **Tag push**: Push any `v*` tag to build that version immediately.