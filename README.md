# stranger-core

Automated CI builder for **Stranger**'s unified Apple proxy core (`MetaCubeX/mihomo`):

- **`LibMihomo.xcframework.zip`**: Unified XCFramework for Apple `NEPacketTunnelProvider` extensions across:
  - `macos-arm64` (Apple Silicon Mac)
  - `ios-arm64` (iPhone device)
  - `ios-arm64-simulator` (iOS Simulator on Apple Silicon)

## Automatic Sync & Triggering

- **Daily auto-sync**: Checks `MetaCubeX/mihomo` latest release daily at `04:00 UTC` (`12:00 CST`), building and publishing a new Release automatically whenever a newer version is available.
- **Manual trigger**: Run **Build Stranger Core (Apple XCFramework)** via `workflow_dispatch` (`mihomo_version=latest` or specific tag, optional `force` rebuild).
- **Tag push**: Push any `v*` tag to trigger an immediate release build.