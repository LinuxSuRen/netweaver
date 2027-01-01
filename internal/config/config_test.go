package config

import "testing"

func TestAllowed(t *testing.T) {
	rules := []string{"192.0.2.0/24", "127.0.0.1"}
	if !Allowed("192.0.2.10:22", rules) {
		t.Fatal("expected CIDR target to be allowed")
	}
	if !Allowed("127.0.0.1:22", rules) {
		t.Fatal("expected host target to be allowed")
	}
	if Allowed("198.51.100.1:22", rules) {
		t.Fatal("unexpected target outside allowlist")
	}
}
