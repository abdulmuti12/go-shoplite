package config

import "testing"

func TestRequiresLongSecret(t *testing.T) {
	t.Setenv("DB_DSN", "any:password@tcp(localhost:3306)/lap")
	t.Setenv("JWT_SECRET", "short")
	if _, e := Load(); e == nil {
		t.Fatal("weak secret accepted")
	}
}
