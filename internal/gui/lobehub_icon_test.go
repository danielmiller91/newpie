package gui

import (
	"testing"

	"github.com/yetone/magpie/internal/agent"
)

func TestLobeHubClientUsesGenericIcon(t *testing.T) {
	for _, client := range agent.Clients() {
		if client.ID == "lobehub" {
			if client.Icon != "generic" {
				t.Fatalf("LobeHub client icon = %q", client.Icon)
			}
			return
		}
	}
	t.Fatal("LobeHub client missing")
}
