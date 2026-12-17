package main

import "testing"

// An address that means every interface is asked on loopback; one that names
// an interface is asked there.
func TestLocal(t *testing.T) {
	t.Parallel()
	for listen, want := range map[string]string{
		":8054":            "127.0.0.1:8054",
		"0.0.0.0:8054":     "127.0.0.1:8054",
		"[::]:8054":        "127.0.0.1:8054",
		"192.0.2.9:8054":   "192.0.2.9:8054",
		"[2001:db8::]:854": "[2001:db8::]:854",
	} {
		if got := local(listen); got != want {
			t.Errorf("local(%q) = %q, want %q", listen, got, want)
		}
	}
}

// A service is told to join through its environment, and a flag that is given
// wins over it (wegweiser's docs/decisions/d58-a-member-is-changed-through-its-own-start.md).
// Not parallel: t.Setenv.
func TestJoinAddress(t *testing.T) {
	t.Setenv("WEGWITNESS_JOIN", "192.0.2.1:8054")
	if got := joinAddress(""); got != "192.0.2.1:8054" {
		t.Errorf("joinAddress with no flag = %q, want the variable", got)
	}
	if got := joinAddress("192.0.2.2:8054"); got != "192.0.2.2:8054" {
		t.Errorf("joinAddress with the flag = %q, want the flag", got)
	}
}
