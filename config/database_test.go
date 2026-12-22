package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsValidDBIdentifier(t *testing.T) {
	valid := []string{"eventease_db", "events", "_app_1", "EventEase2027"}
	for _, name := range valid {
		if !isValidDBIdentifier(name) {
			t.Errorf("expected %q to be valid DB identifier", name)
		}
	}

	invalid := []string{"", "1db", "event-db", "db; DROP TABLE events;--", "event ease", `db"name`}
	for _, name := range invalid {
		if isValidDBIdentifier(name) {
			t.Errorf("expected %q to be invalid DB identifier", name)
		}
	}
}

func TestEscapeDSNValue(t *testing.T) {
	got := escapeDSNValue(`p@ss'w\ord`)
	want := `'p@ss\'w\\ord'`
	if got != want {
		t.Fatalf("escapeDSNValue() = %q, want %q", got, want)
	}
}

func TestLoadEnvFile(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	content := "# comment\nEVENTEASE_TEST_A=hello\nEVENTEASE_TEST_B=\"world value\"\nEVENTEASE_TEST_C='single'\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp env file: %v", err)
	}

	t.Setenv("EVENTEASE_TEST_PREEXISTING", "keep")
	_ = os.Unsetenv("EVENTEASE_TEST_A")
	_ = os.Unsetenv("EVENTEASE_TEST_B")
	_ = os.Unsetenv("EVENTEASE_TEST_C")
	t.Cleanup(func() {
		_ = os.Unsetenv("EVENTEASE_TEST_A")
		_ = os.Unsetenv("EVENTEASE_TEST_B")
		_ = os.Unsetenv("EVENTEASE_TEST_C")
	})

	if err := LoadEnvFile(envPath); err != nil {
		t.Fatalf("LoadEnvFile returned error: %v", err)
	}

	if got := os.Getenv("EVENTEASE_TEST_A"); got != "hello" {
		t.Errorf("EVENTEASE_TEST_A = %q, want %q", got, "hello")
	}
	if got := os.Getenv("EVENTEASE_TEST_B"); got != "world value" {
		t.Errorf("EVENTEASE_TEST_B = %q, want %q", got, "world value")
	}
	if got := os.Getenv("EVENTEASE_TEST_C"); got != "single" {
		t.Errorf("EVENTEASE_TEST_C = %q, want %q", got, "single")
	}
}

func TestLoadEnvFileMissingIgnored(t *testing.T) {
	if err := LoadEnvFile(filepath.Join(t.TempDir(), "does-not-exist.env")); err != nil {
		t.Fatalf("expected missing .env to be ignored, got: %v", err)
	}
}

