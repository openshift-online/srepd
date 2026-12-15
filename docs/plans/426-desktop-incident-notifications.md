# Desktop notifications for newly retrieved incidents

## Context
Offer an opt-in (default off) desktop notification when a newly seen, triggered incident requiring acknowledgement appears in the current assignment view. Existing `updatedIncidentListMsg` handling already compares previous and current incident IDs; no new polling logic should be needed.

## Approach
Use the existing new-ID detection in `pkg/tui/tui.go`, gated by a boolean `desktop_notifications` setting (default false). Deliver one generic notification per successful refresh asynchronously via a Bubble Tea command so the UI remains responsive; no sound code (desktop policy handles it). Suppress the first successful network fetch, including an empty result. `updatedIncidentListMsg` is also used for local table rebuilds, so mark actual results from `updateIncidentList` as fetched and ignore local replays for notification/baseline tracking. Supported builds are Linux and macOS (amd64/arm64, `.goreleaser.yaml`); use fixed-argument `notify-send` (Linux) / `osascript` (macOS) with a short timeout and log failures without disrupting the TUI. Notify only if at least one newly fetched ID has `Status == "triggered"`, no acknowledgements (`acknowledged`), and is assigned to the current user (`AssignedToUser`) or the model is in Team mode (`teamMode`). Team mode includes other assignees; You mode excludes them. Use one generic message per fetch, with no incident details exposed. Do not notify again just because the user toggles between You and Team views. Urgency filtering is not part of this request.

## Files to modify
- `pkg/tui/tui.go`, `pkg/tui/commands.go` — new-incident path, actual-fetch marker and platform notification command.
- `pkg/config/config.go`, `pkg/config/generate.go` — optional setting and generated config template (including wizard-generated new configs); Viper reads YAML and `SREPD_` environment keys (`cmd/root.go`).
- `pkg/tui/model.go` — read setting at model construction and track whether first real fetch succeeded.
- `pkg/tui/*_test.go`, `pkg/config/*_test.go` — state/dispatch and generated-config tests.
- `README.md`, `docs/configuration.md` — document new setting and platform behavior.

## Reuse
- `pkg/tui/tui.go`: `updatedIncidentListMsg` already collects `newIDs`; `PollIncidentsMsg` refreshes every 15 seconds (`pkg/tui/model.go`). `AssignedToUser` and `acknowledged` (`pkg/tui/commands.go`) plus `teamMode` (`pkg/tui/views.go`, `pkg/tui/msgHandlers.go`) define assignment/ack scope. Many local UI actions replay `updatedIncidentListMsg` without fetching; first-fetch detection must account for those, rather than treating the first replay as baseline.

## Steps
- [x] Confirm one notification per refresh, no startup notification, generic wording, no forced audio; cover Linux and macOS.
- [x] Select Linux `notify-send` and macOS `osascript` as thin adapters to each desktop notification service; no suitable existing shared notifier in project, no new dependency. Log failure (e.g. no executable or no graphical session); do not show a misleading success in TUI.
- [x] Write failing tests for disabled/enabled state, first fetched list (including empty), local rebuild and failed fetch, unchanged IDs, multiple new IDs (single notification), triggered vs acknowledged (including inconsistent ack data), own assignment vs other's in You/Team modes; test notifier command construction and failures without requiring a live desktop; implement.
- [x] Document setting in `README.md` and `docs/configuration.md`, generated config, OS/desktop dependencies and sound delegated to desktop; verify platform behavior where available.

## Verification
- Run affected Go tests; run `gofmt -s -l cmd pkg`, `go vet ./...`, `go test ./... -count=1`, `CGO_ENABLED=1 go test -race ./... -count=1`, `golangci-lint run --timeout 5m`, plan-doc presence and README-diff checks in parallel before any commit. Manually check `SREPD_DESKTOP_NOTIFICATIONS=true` on Linux/macOS desktop sessions where available; verify no first-fetch popup, one popup per subsequent fetch with new qualifying incidents, and no popup after switching views or without a graphical notification service.

## Lesson learned from fix
`AutomaticEnv` resolves an environment-only key through Viper accessors, but `AllSettings` does not enumerate it. When filling a missing optional key, use `viper.SetDefault`, not `viper.Set`: a `Set` override has higher precedence than the environment and can silently replace an explicit `SREPD_DESKTOP_NOTIFICATIONS=true` with the default `false`. Viper defaults preserve the existing precedence of environment, config, and explicit overrides.
