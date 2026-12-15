package tui

import (
	"errors"
	"reflect"
	"runtime"
	"testing"

	"github.com/PagerDuty/go-pagerduty"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/openshift-online/srepd/pkg/launcher"
	"github.com/openshift-online/srepd/pkg/pd"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func notificationIncident(id, status, assignee string, acked bool) pagerduty.Incident {
	i := pagerduty.Incident{APIObject: pagerduty.APIObject{ID: id}, Status: status}
	if assignee != "" {
		i.Assignments = []pagerduty.Assignment{{Assignee: pagerduty.APIObject{ID: assignee}}}
	}
	if acked {
		i.Acknowledgements = []pagerduty.Acknowledgement{{Acknowledger: pagerduty.APIObject{ID: assignee}}}
	}
	return i
}

func notificationCommandCount(cmd tea.Cmd) int {
	if cmd == nil {
		return 0
	}
	// Compare the command function's code address without executing a desktop
	// command (or a Bubble Tea timer) in the test.
	if reflect.ValueOf(cmd).Pointer() == reflect.ValueOf(desktopNotificationCmd()).Pointer() {
		return 1
	}
	if batch, ok := cmd().(tea.BatchMsg); ok {
		count := 0
		for _, child := range batch {
			count += notificationCommandCount(child)
		}
		return count
	}
	return 0
}

func TestDesktopIncidentNotifications(t *testing.T) {
	own := notificationIncident("OWN", "triggered", "ME", false)
	other := notificationIncident("OTHER", "triggered", "THEM", false)
	baseline := notificationIncident("BASE", "triggered", "ME", false)

	tests := []struct {
		name         string
		enabled      bool
		teamMode     bool
		initial      []pagerduty.Incident
		incoming     []pagerduty.Incident
		initialError error
		localReplay  bool
		wantNotify   bool
	}{
		{"disabled", false, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline, own}, nil, false, false},
		{"own triggered", true, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline, own}, nil, false, true},
		{"other in You mode", true, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline, other}, nil, false, false},
		{"other in Team mode", true, true, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline, other}, nil, false, true},
		{"acknowledged status", true, true, nil, []pagerduty.Incident{notificationIncident("A", "acknowledged", "THEM", true)}, nil, false, false},
		{"triggered but acknowledged", true, true, nil, []pagerduty.Incident{notificationIncident("A", "triggered", "THEM", true)}, nil, false, false},
		{"unchanged IDs", true, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline}, nil, false, false},
		{"two new IDs condense", true, true, nil, []pagerduty.Incident{own, other}, nil, false, true},
		{"empty first fetch establishes baseline", true, false, nil, []pagerduty.Incident{own}, nil, false, true},
		{"failed first fetch does not establish baseline", true, false, nil, []pagerduty.Incident{own}, errors.New("fetch failed"), false, false},
		{"local replay does not notify", true, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{baseline, own}, nil, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := createTestModel()
			m.config = &pd.Config{CurrentUser: &pagerduty.User{APIObject: pagerduty.APIObject{ID: "ME"}}}
			m.desktopNotifications = tt.enabled
			m.teamMode = tt.teamMode
			first, _ := m.Update(updatedIncidentListMsg{incidents: tt.initial, fetched: true, err: tt.initialError})
			m = first.(model)
			if tt.initialError != nil {
				assert.False(t, m.incidentListFetched)
				result, cmd := m.Update(updatedIncidentListMsg{incidents: tt.incoming, fetched: true})
				assert.True(t, result.(model).incidentListFetched)
				assert.Equal(t, 0, notificationCommandCount(cmd), "retry is the first successful fetch")
				return
			}
			assert.True(t, m.incidentListFetched)
			msg := updatedIncidentListMsg{incidents: tt.incoming, fetched: !tt.localReplay}
			result, cmd := m.Update(msg)
			m = result.(model)
			// Inspect command identity without executing the desktop notifier.
			if tt.wantNotify {
				assert.Equal(t, 1, notificationCommandCount(cmd))
			} else {
				assert.Equal(t, 0, notificationCommandCount(cmd))
			}
		})
	}
}

func TestDesktopNotificationsSkipFirstSuccessfulFetch(t *testing.T) {
	m := createTestModel()
	m.config = &pd.Config{CurrentUser: &pagerduty.User{APIObject: pagerduty.APIObject{ID: "ME"}}}
	m.desktopNotifications = true
	// Even after an unrelated local rebuild, the first real fetch is the baseline.
	result, _ := m.Update(updatedIncidentListMsg{incidents: nil})
	m = result.(model)
	assert.False(t, m.incidentListFetched)
	result, cmd := m.Update(updatedIncidentListMsg{incidents: []pagerduty.Incident{notificationIncident("FIRST", "triggered", "ME", false)}, fetched: true})
	m = result.(model)
	assert.True(t, m.incidentListFetched)
	assert.Equal(t, 0, notificationCommandCount(cmd))
}

func TestDesktopNotificationConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	makeModel := func() model {
		result, _ := InitialModelWithConfig(&pd.Config{}, nil, launcher.ClusterLauncher{}, launcher.ClusterLauncher{}, false, nil, nil, nil, "", nil)
		return result.(model)
	}
	assert.False(t, makeModel().desktopNotifications)
	viper.Set("desktop_notifications", true)
	assert.True(t, makeModel().desktopNotifications)
}

func TestDesktopNotificationCommand(t *testing.T) {
	name, args := desktopNotificationCommand("linux")
	assert.Equal(t, "notify-send", name)
	assert.Equal(t, []string{"SREPD", "New incidents need acknowledgement"}, args)
	name, args = desktopNotificationCommand("darwin")
	assert.Equal(t, "osascript", name)
	assert.Equal(t, []string{"-e", `display notification "New incidents need acknowledgement" with title "SREPD"`}, args)
	name, _ = desktopNotificationCommand("windows")
	assert.Empty(t, name)

	// Missing notification utility must not interrupt the TUI.
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		t.Setenv("PATH", t.TempDir())
		logs := captureLog(t)
		assert.Nil(t, desktopNotificationCmd()())
		assert.Contains(t, logs.String(), "desktop notification failed")
	}
}
