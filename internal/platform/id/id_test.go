package id

import (
	"testing"
)

func TestNew(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := New()
		if len(id) != 26 {
			t.Errorf("ULID should be 26 chars, got %d: %s", len(id), id)
		}
		if ids[id] {
			t.Errorf("Duplicate ID generated: %s", id)
		}
		ids[id] = true
	}
	t.Logf("Sample IDs: %s, %s, %s", New(), New(), New())
}
