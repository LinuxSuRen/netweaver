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

func TestValidateLoopbackAllowsExampleSecrets(t *testing.T) {
	c := Config{Listen: "127.0.0.1:8080", EnrollmentSecret: "change-me-in-production", OperatorToken: "change-me-operator"}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestValidateRejectsWeakSecretsOnNonLoopback(t *testing.T) {
	c := Config{Listen: "0.0.0.0:8080", EnrollmentSecret: "short", OperatorToken: "short"}
	if err := c.Validate(); err == nil {
		t.Fatal("expected weak secret rejection")
	}
}
