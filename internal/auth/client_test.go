package auth

import "testing"

func TestPKCEChallengeDeterministic(t *testing.T) {
	got := pkceChallenge("abc")
	if got == "" {
		t.Fatal("empty challenge")
	}
	if got != "ungWv48Bz-pBQUDeXa4iI7ADYaOWF3qctBD_YfIAFa0" {
		t.Fatalf("unexpected challenge: %s", got)
	}
}

func TestRandomLen(t *testing.T) {
	a := random(16)
	b := random(16)
	if a == b {
		t.Fatal("random generated same values")
	}
}
