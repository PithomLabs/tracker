package exec

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestRunEcho(t *testing.T) {
	rec, err := Run(Request{Argv: []string{"echo", "hello"}, Workdir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if rec.ExitCode != 0 || !strings.Contains(rec.Output, "hello") {
		t.Fatalf("rec = %+v", rec)
	}
	if !strings.HasPrefix(rec.BinaryHash, "sha256:") || rec.OutputSHA == "" {
		t.Fatalf("provenance missing: %+v", rec)
	}
}

func TestExitCodeIsData(t *testing.T) {
	rec, err := Run(Request{Argv: []string{"sh", "-c", "exit 3"}, Workdir: t.TempDir()})
	if err != nil {
		t.Fatalf("exit code must be data, got err: %v", err)
	}
	if rec.ExitCode != 3 {
		t.Fatalf("exit = %d", rec.ExitCode)
	}
}

func TestMissingBinary(t *testing.T) {
	if _, err := Run(Request{Argv: []string{"tracker-no-such-bin"}, Workdir: t.TempDir()}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Run(Request{Workdir: t.TempDir()}); err == nil {
		t.Fatal("empty argv must fail")
	}
}

func TestTimeout(t *testing.T) {
	_, err := Run(Request{Argv: []string{"sleep", "30"}, Workdir: t.TempDir(), Timeout: 100 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout, got %v", err)
	}
}

func TestTruncation(t *testing.T) {
	rec, err := Run(Request{Argv: []string{"sh", "-c", "head -c 3000 /dev/zero | tr '\\0' x"}, Workdir: t.TempDir(), MaxOut: 100})
	if err != nil {
		t.Fatal(err)
	}
	if !rec.Truncated || len(rec.Output) != 100 {
		t.Fatalf("truncated=%v len=%d", rec.Truncated, len(rec.Output))
	}
}

func TestEnvSanitized(t *testing.T) {
	t.Setenv("TRACKER_CANARY", "must-not-leak")
	t.Setenv("PATH", os.Getenv("PATH"))
	rec, err := Run(Request{Argv: []string{"env"}, Workdir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rec.Output, "TRACKER_CANARY") {
		t.Fatal("canary leaked into child env")
	}
	if !strings.Contains(rec.Output, "GOPROXY=off") {
		t.Fatal("forced env missing")
	}
}
