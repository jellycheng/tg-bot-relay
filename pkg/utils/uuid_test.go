package utils

import "testing"

func TestUUIDUnique(t *testing.T) {
	seen := make(map[string]struct{}, 32)
	for i := 0; i < 32; i++ {
		id, err := UUID()
		if err != nil {
			t.Fatalf("UUID: %v", err)
		}
		if id == "" {
			t.Fatal("UUID returned empty id")
		}
		if _, ok := seen[id]; ok {
			t.Fatalf("duplicate UUID %s", id)
		}
		seen[id] = struct{}{}
	}
}
