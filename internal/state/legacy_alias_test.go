package state

import (
	"os"
	"reflect"
	"testing"
)

func TestReadNormalizesLegacyCodeBuddyAgentAlias(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(Dir(home), 0o755); err != nil {
		t.Fatal(err)
	}
	raw := []byte(`{"installed_agents":["codebuddy","claude-code","workbuddy"],"persona":"gentleman"}`)
	if err := os.WriteFile(Path(home), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Read(home)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	want := []string{"workbuddy", "claude-code"}
	if !reflect.DeepEqual(got.InstalledAgents, want) {
		t.Fatalf("InstalledAgents = %v, want %v", got.InstalledAgents, want)
	}
	if got.Persona != "gentleman" {
		t.Fatalf("Persona = %q, want gentleman (unrelated state must be preserved)", got.Persona)
	}
}
