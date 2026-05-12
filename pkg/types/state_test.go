package types

import "testing"

func TestStateString(t *testing.T) {
	if StateIDLE.String() != "IDLE" {
		t.Errorf("StateIDLE.String() = %q, want %q", StateIDLE.String(), "IDLE")
	}
	if StateRUNNING.String() != "RUNNING" {
		t.Errorf("StateRUNNING.String() = %q, want %q", StateRUNNING.String(), "RUNNING")
	}
	if StateABORTED.String() != "ABORTED" {
		t.Errorf("StateABORTED.String() = %q, want %q", StateABORTED.String(), "ABORTED")
	}
	if State(99).String() != "UNKNOWN" {
		t.Errorf("State(99).String() = %q, want %q", State(99).String(), "UNKNOWN")
	}
}

func TestAllStatesHaveNames(t *testing.T) {
	for s := StateIDLE; s <= StateABORTED; s++ {
		if s.String() == "UNKNOWN" {
			t.Errorf("State %d has no name", s)
		}
	}
}
