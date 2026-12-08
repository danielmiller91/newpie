package agent

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/yetone/magpie/internal/usage"
)

func TestFlowDownAndBobAreClients(t *testing.T) {
	for ua, want := range map[string]string{
		"FlowDown/1234 CFNetwork/1568.100.1 Darwin/24.0.0": "flowdown",
		"Bob/2.0.1 CFNetwork/1568.100.1 Darwin/24.0.0":     "bob",
		"Bobby/1.0": "Bobby",
	} {
		if got := usage.AgentOf(ua); got != want {
			t.Errorf("%q: %q, want %q", ua, got, want)
		}
	}
	for id, icon := range map[string]string{"flowdown": "flowdown-color", "bob": "generic"} {
		if !slices.ContainsFunc(Clients(), func(a *Agent) bool { return a.ID == id && a.Icon == icon }) {
			t.Errorf("%s isn't a client the Usage views draw", id)
		}
	}
	if _, err := os.Stat(filepath.Join("..", "gui", "assets", "icons", "flowdown-color.svg")); err != nil {
		t.Error(err)
	}
}
