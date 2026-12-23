package access

import "testing"

func TestEmployeeScopeAllows(t *testing.T) {
	restricted := &EmployeeScope{ids: map[int64]struct{}{1: {}, 2: {}}}

	if !restricted.Allows(2) || restricted.Allows(3) {
		t.Fatal("a restricted scope should allow only its own ids")
	}

	if !(&EmployeeScope{unrestricted: true}).Allows(99) {
		t.Fatal("an unrestricted scope allows everyone")
	}

	if got := len(keys(restricted.ids)); got != 2 {
		t.Fatalf("expected 2 keys, got %d", got)
	}
}
