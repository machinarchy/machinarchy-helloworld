package main

import "testing"

func TestEnvOr(t *testing.T) {
	t.Setenv("MACHINARCHY_TEST_ADDR", "")
	if got := envOr("MACHINARCHY_TEST_ADDR", ":8080"); got != ":8080" {
		t.Fatalf("empty env: got %q, want fallback", got)
	}
	t.Setenv("MACHINARCHY_TEST_ADDR", "127.0.0.1:9090")
	if got := envOr("MACHINARCHY_TEST_ADDR", ":8080"); got != "127.0.0.1:9090" {
		t.Fatalf("set env: got %q, want env value", got)
	}
}
