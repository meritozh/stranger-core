# stranger-core

Automated CI builder for **Stranger**'s proxy core (`MetaCubeX/mihomo`):

- **macOS**: `mihomo-darwin-arm64.tar.gz`, `mihomo-darwin-amd64.tar.gz`, `mihomo-darwin-universal.tar.gz`
- **iOS (`NEPacketTunnelProvider`)**: `LibMihomo.xcframework.zip` (arm64 device + arm64/x86_64 simulator, built with `-tags with_gvisor` and 36 MB Go memory limit for iOS's 50 MB PacketTunnel ceiling)

## Triggering a build

Run the **Build Stranger Core** workflow manually with a `mihomo_version` (e.g. `v1.19.34`), or push a tag `v1.19.34`.