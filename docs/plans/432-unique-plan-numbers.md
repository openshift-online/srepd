# Plan 432: Unique Plan Numbers

## Context

`docs/plans/` accumulated 43 plan documents with 13 duplicate number groups: numbers 055 (10 files), 059 (8), 060 (3), 061 (5), 062 (2), 090 (2), 094 (2), 357 (3), 383 (2), 391 (2), 394 (2), 417 (2), and 426 (2). One file (`add-colors-docs.md`) had no number at all. CONVENTIONS.md stated numbers are sequential but nothing enforced uniqueness.

## Plan / Solution

1. Add `internal/plandocs` package with `Analyze()` and `Violations()` functions that detect duplicate plan numbers and unnumbered files from a list of filenames.
2. Add table-driven unit tests for the analysis logic.
3. Add a repo invariant test `TestPlanDocsInvariant` that reads `docs/plans/` live and fails if any number is duplicated or any plan lacks an `NNN-` prefix.
4. Renumber all duplicate/unnumbered files: earliest-committed file keeps its number; ties broken alphabetically. New numbers start at 433 and are assigned in order of old number, then first-commit date.
5. Fix all intra-plan cross-references to moved files.
6. Add `make plan-numbers-check` Makefile target.
7. Add `plan-numbers` CI job to `.github/workflows/go-ci.yml`.
8. Document the uniqueness rule in CONVENTIONS.md and AGENTS.md.

## Old → New Mapping

| Old filename | New filename |
|---|---|
| 055-ci-hardening.md | 433-ci-hardening.md |
| 055-fix-incident-view-formatting.md | 434-fix-incident-view-formatting.md |
| 055-chord-keys.md | 435-chord-keys.md |
| 055-eager-prefetch.md | 436-eager-prefetch.md |
| 055-test-coverage-boost.md | 437-test-coverage-boost.md |
| 055-log-viewer-pane.md | 438-log-viewer-pane.md |
| 055-claude-cli-integration.md | 439-claude-cli-integration.md |
| 055-dev-mode.md | 440-dev-mode.md |
| 055-tabbed-navigation.md | 441-tabbed-navigation.md |
| 059-lessons-learned-convention.md | 442-lessons-learned-convention.md |
| 059-fix-dev-mode-reorder.md | 443-fix-dev-mode-reorder.md |
| 059-terminal-integration-tests.md | 444-terminal-integration-tests.md |
| 059-test-coverage-boost-2.md | 445-test-coverage-boost-2.md |
| 059-chord-help-update.md | 446-chord-help-update.md |
| 059-fix-actions-no-selection.md | 447-fix-actions-no-selection.md |
| 059-flash-notifications.md | 448-flash-notifications.md |
| 060-fix-terminal-blocking.md | 449-fix-terminal-blocking.md |
| 060-llm-api-providers.md | 450-llm-api-providers.md |
| 061-restructure-log-levels.md | 451-restructure-log-levels.md |
| 061-incident-viewer-layout-redesign.md | 452-incident-viewer-layout-redesign.md |
| 061-test-coverage-medium.md | 453-test-coverage-medium.md |
| 061-configurable-agent-cli.md | 454-configurable-agent-cli.md |
| 062-ambient-watcher.md | 455-ambient-watcher.md |
| 090-async-ocm-authentication.md | 456-async-ocm-authentication.md |
| 094-upgrade-ci-actions-node24.md | 457-upgrade-ci-actions-node24.md |
| 357-fix-watcher-right-border.md | 458-fix-watcher-right-border.md |
| 357-ctrl-h-docs-view.md | 459-ctrl-h-docs-view.md |
| 383-fix-rosa-boundary-direct-execution.md | 460-fix-rosa-boundary-direct-execution.md |
| 391-tui-testing-infrastructure.md | 461-tui-testing-infrastructure.md |
| 394-vertex-bedrock-providers.md | 462-vertex-bedrock-providers.md |
| 417-macos-user-apps-tcc-translation.md | 463-macos-user-apps-tcc-translation.md |
| 426-desktop-incident-notifications.md | 464-desktop-incident-notifications.md |
| add-colors-docs.md | 465-add-colors-docs.md |

## Files Modified

- `internal/plandocs/plandocs.go` — new package
- `internal/plandocs/plandocs_test.go` — unit tests + invariant test
- `docs/plans/433-*.md` through `docs/plans/465-*.md` — renamed files
- `Makefile` — new `plan-numbers-check` target
- `.github/workflows/go-ci.yml` — new `plan-numbers` job
- `AGENTS.md` — added `plan-numbers-check` to command table
- `CONVENTIONS.md` — added uniqueness rule under Plan Documents

## Verification

```bash
# Invariant passes
go test ./internal/plandocs/... -run TestPlanDocsInvariant -v

# Throwaway duplicate triggers failure
touch docs/plans/001-test.md
go test ./internal/plandocs/... -run TestPlanDocsInvariant -v  # FAIL
rm docs/plans/001-test.md

# All pre-commit checks pass
gofmt -s -l cmd pkg internal
go vet ./...
go test ./... -count=1
CGO_ENABLED=1 go test -race ./... -count=1
```
