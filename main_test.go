package main

import "testing"

func TestEnvOrDefault(t *testing.T) {
	t.Setenv("GIN_DEMO_TEST_VALUE", "configured")
	if got := envOrDefault("GIN_DEMO_TEST_VALUE", "fallback"); got != "configured" {
		t.Fatalf("envOrDefault() = %q, want %q", got, "configured")
	}

	if got := envOrDefault("GIN_DEMO_MISSING_VALUE", "fallback"); got != "fallback" {
		t.Fatalf("envOrDefault() = %q, want %q", got, "fallback")
	}
}
