# Inject desktop notifier for testability

## Problem

`deliverDesktopNotification()` in `pkg/tui/commands.go` calls `exec.CommandContext`
directly, bypassing the model's existing `CommandExecutor`. The existing test helper
`notificationCommandCount()` in `pkg/tui/desktop_notifications_test.go` works around
this by comparing function-pointer addresses with `reflect`, which is fragile and
prevents testing actual call counts. It also cannot distinguish between "Notify was
called once" and "Notify was called twice but batched" without executing real
subprocess commands.

## Approach

Add a small `DesktopNotifier` interface with a single `Notify() tea.Cmd` method and
inject it into the model. The handler for `updatedIncidentListMsg` in `tui.go` calls
`m.desktopNotifier.Notify()` instead of `desktopNotificationCmd()`. The default
production implementation (`execDesktopNotifier`) wraps `desktopNotificationCommand`
and runs through the model's `CommandExecutor` with the same 3-second timeout. A nil
guard in the handler preserves backward compatibility for test models that don't set
the field. Both `InitialModel` and `InitialModelWithConfig` set the default.

## Design decisions

- Interface has one method (`Notify() tea.Cmd`) — matches the single call site.
- `execDesktopNotifier` takes `executor CommandExecutor` and `goos string` so the
  default notifier can be tested independently of real subprocesses.
- `desktopNotificationCmd()` and `deliverDesktopNotification()` are removed because
  they become dead code after the handler moves to the interface. The linter would
  flag them.
- Nil guard in the handler: `if m.desktopNotifier != nil` — existing test models
  built with `createTestModel()` (which don't set `desktopNotifier`) keep working
  without change.

## Files changed

- `pkg/tui/commands.go` — add `DesktopNotifier` interface and `execDesktopNotifier`;
  remove `desktopNotificationCmd()` and `deliverDesktopNotification()`
- `pkg/tui/model.go` — add `desktopNotifier DesktopNotifier` field; set default in
  both `InitialModel` and `InitialModelWithConfig`
- `pkg/tui/tui.go` — handler uses `m.desktopNotifier.Notify()` with nil guard
- `pkg/tui/desktop_notifications_test.go` — replace `notificationCommandCount` and
  reflect-based assertions with `fakeNotifier` counter; delete PATH test; add new
  case for disappearing+arriving incident; add default-notifier unit tests

## Lessons Learned

See also: [docs/plans/426-desktop-incident-notifications.md](426-desktop-incident-notifications.md)
for the original implementation; this plan is a follow-up refactor.

The reflect function-pointer comparison technique used in `notificationCommandCount`
is fragile: it only works for functions with no captured state (closures always
compare unequal to themselves), it ties test assertions to implementation details of
the return value rather than observable behavior (call count), and it requires
executing every _other_ returned command to discover nested notifications. The lesson:
when testing "was an effect triggered?", inject a seam (interface field on the model)
so tests can count calls directly without pattern-matching on function identity or
running real I/O.

The `deliverDesktopNotification` function used `exec.CommandContext` directly instead
of the model's `CommandExecutor`. This is the same class of problem: bypassing the
injection seam makes the code impossible to unit-test without real subprocess
execution. New commands that need to run subprocesses should route through
`m.cmdExecutor` or a purpose-specific injected interface.
