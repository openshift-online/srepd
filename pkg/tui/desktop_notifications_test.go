package tui

import (
	"errors"
	"fmt"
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

type fakeNotifier struct {
	count int
}

func (f *fakeNotifier) Notify() tea.Cmd {
	f.count++
	return nil
}

func newTestModelWithNotifier() (model, *fakeNotifier) {
	m := createTestModel()
	m.config = &pd.Config{CurrentUser: &pagerduty.User{APIObject: pagerduty.APIObject{ID: "ME"}}}
	fake := &fakeNotifier{}
	m.desktopNotifier = fake
	return m, fake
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
		{"disappears and new qualifying arrives", true, false, []pagerduty.Incident{baseline}, []pagerduty.Incident{own}, nil, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, fake := newTestModelWithNotifier()
			m.desktopNotifications = tt.enabled
			m.teamMode = tt.teamMode
			first, _ := m.Update(updatedIncidentListMsg{incidents: tt.initial, fetched: true, err: tt.initialError})
			m = first.(model)
			if tt.initialError != nil {
				assert.False(t, m.incidentListFetched)
				result, _ := m.Update(updatedIncidentListMsg{incidents: tt.incoming, fetched: true})
				assert.True(t, result.(model).incidentListFetched)
				assert.Equal(t, 0, fake.count, "retry is the first successful fetch")
				return
			}
			assert.True(t, m.incidentListFetched)
			msg := updatedIncidentListMsg{incidents: tt.incoming, fetched: !tt.localReplay}
			_, _ = m.Update(msg)
			if tt.wantNotify {
				assert.Equal(t, 1, fake.count)
			} else {
				assert.Equal(t, 0, fake.count)
			}
		})
	}
}

func TestDesktopNotificationsSkipFirstSuccessfulFetch(t *testing.T) {
	m, fake := newTestModelWithNotifier()
	m.desktopNotifications = true
	// Even after an unrelated local rebuild, the first real fetch is the baseline.
	result, _ := m.Update(updatedIncidentListMsg{incidents: nil})
	m = result.(model)
	assert.False(t, m.incidentListFetched)
	result, _ = m.Update(updatedIncidentListMsg{incidents: []pagerduty.Incident{notificationIncident("FIRST", "triggered", "ME", false)}, fetched: true})
	m = result.(model)
	assert.True(t, m.incidentListFetched)
	assert.Equal(t, 0, fake.count)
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
}

func TestDefaultDesktopNotifier(t *testing.T) {
	t.Run("linux uses notify-send with correct args", func(t *testing.T) {
		mock := &mockCommandExecutor{}
		n := &execDesktopNotifier{executor: mock, goos: "linux"}
		cmd := n.Notify()
		assert.NotNil(t, cmd)
		msg := cmd()
		assert.Nil(t, msg)
		assert.Equal(t, "notify-send", mock.name)
		assert.Equal(t, []string{"SREPD", "New incidents need acknowledgement"}, mock.args)
	})

	t.Run("darwin uses osascript with correct args", func(t *testing.T) {
		mock := &mockCommandExecutor{}
		n := &execDesktopNotifier{executor: mock, goos: "darwin"}
		cmd := n.Notify()
		assert.NotNil(t, cmd)
		msg := cmd()
		assert.Nil(t, msg)
		assert.Equal(t, "osascript", mock.name)
		assert.Equal(t, []string{"-e", `display notification "New incidents need acknowledgement" with title "SREPD"`}, mock.args)
	})

	t.Run("unsupported OS runs nothing", func(t *testing.T) {
		mock := &mockCommandExecutor{}
		n := &execDesktopNotifier{executor: mock, goos: "windows"}
		cmd := n.Notify()
		assert.NotNil(t, cmd)
		msg := cmd()
		assert.Nil(t, msg)
		assert.Empty(t, mock.name, "executor should not be called for unsupported OS")
	})

	t.Run("executor error is logged and does not panic", func(t *testing.T) {
		mock := &mockCommandExecutor{err: fmt.Errorf("notification daemon not running")}
		n := &execDesktopNotifier{executor: mock, goos: "linux"}
		logs := captureLog(t)
		cmd := n.Notify()
		assert.NotNil(t, cmd)
		msg := cmd()
		assert.Nil(t, msg)
		assert.Contains(t, logs.String(), "desktop notification failed")
	})
}
