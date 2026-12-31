# Custom build

This repository is a personal customization of [yetone/magpie](https://github.com/yetone/magpie), based on the upstream v0.1.8108 snapshot. The original project is MIT licensed; see [LICENSE](../LICENSE) and [THIRD_PARTY_NOTICES](../THIRD_PARTY_NOTICES). Upstream releases are published at [yetone/magpie-releases](https://github.com/yetone/magpie-releases).

## Changes

### Simplified UI shell

- The sidebar hides Sessions, Artifacts, Skydive and Gateway; Settings keeps only the proxy panel. Settings, Privacy, Observability and Sync tabs are hidden, and the Settings entry in the sidebar is replaced by a standalone Proxy view.
- The Library page drops the Discover marketplace, Hooks/Environment/Subagents/Commands/Rules/Claude plugins/RTK/billion-context/context-mode tabs, the Pi package tab and the Artifacts page.
- The Add Provider sheet no longer fetches or shows paid partner listings (`PartnersURL` is empty and the partner query returns an empty list).
- The Agents page no longer renders the remote computers panel.
- The built-in plugins `sessions`, `skydive` and `otel` are not registered. Claude Desktop, Claude Science and the Claude Code helper entries are omitted from the built-in agent list.
- Lightweight mode is always on (`Settings.LightweightOn` returns true).
- Upstream update checks are disabled unless `MAGPIE_CUSTOM_UPDATE_FEED` is set.
- Windows builds run portably: launching the executable does not copy it into a programs folder or forward to an installed `magpie.exe`, and the single-instance id uses a `.custom` suffix so it does not collide with the upstream app.

### External memory bridge

- `internal/memlogbridge` talks to an external memory engine through three providers: `memlog` CLI, a generic CLI and HTTP. Configuration lives in `~/.config/magpie/memory-provider.json`.
- Defaults are discovered from the `magpie` Library MCP entry named `memlog`, then from `MEMLOG_EXE` and `MEMLOG_DATA_DIR`, then from `memlog` on `PATH` and `~/.memlog`.
- `internal/gui/memlog_api.go` exposes `GET /api/memlog/status`, `GET|POST /api/memlog/config`, `POST /api/memlog/explain`, `POST /api/memlog/sleep`, `POST /api/memlog/profile`, `POST /api/memlog/record` and `POST /api/memlog/retract`.
- The Library memory view (`internal/gui/assets/plugins/library/memlog_view.js`) renders the provider status, profile, search hits and sync action on the Memory page, and supports editing the profile, recording new memories and retracting hits.
- `TestMemlogBridgeIntegration` runs against a real `memlog` executable named by `MEMLOG_EXE` or found on `PATH`; it skips when neither is present.

### Token usage board

- `internal/tokenboard` reads local usage logs from Codex and Pi session logs, plus the optional mytoken SQLite database (`MYTOKEN_DB`) and magpie's own `usage.jsonl`. Claude usage is excluded.
- `internal/gui/tokenboard_api.go` exposes `GET /api/tokenboard/overview?days=&year=&refresh=`.
- The Usage page (`internal/gui/assets/plugins/usage/page.js`) replaces its tabs with Token usage (daily stacked bar chart and yearly heatmap, `tokenboard.js`) and Account quotas (the original usage pane).

### Minimal proxy view

- `internal/gui/assets/proxy_view.js` replaces the Settings page with a single proxy card backed by `/api/settings`: follow the system proxy, direct connection, or a custom `http://`/`https://`/`socks5://` URL.

## Build

Requires Go 1.26 or newer. From the repository root on Windows:

```sh
go build -tags "production grpcnotrace" -trimpath -ldflags="-s -w -X main.version=v0.1.8108-custom.2" -o magpie-custom.exe .
```

The UI assets are embedded from `internal/gui/assets`, so the binary is self-contained. The upstream GitHub Actions workflows were removed from this repository because they build, sign and publish through the upstream release pipeline.
