// Package exec runs owner-authorized commands as ordinary local processes.
// There is deliberately NO sandboxing or security isolation in this POC:
// commands run with the launcher's privileges. The guarantees provided are
// argv-exact authorization, no shell, binary hashing, timeouts, output caps,
// a sanitized environment, and full provenance. Do not claim more.
package exec

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/PithomLabs/tracker/internal/domain"
)

// Default bounds for local command execution.
const (
	DefaultTimeout   = 10 * time.Minute
	DefaultMaxOutput = 1 << 20
)

// passEnv is the complete environment allowlist inherited from the parent.
// Everything else is dropped; secrets must never reach child processes.
var passEnv = []string{
	"PATH", "HOME", "TMPDIR", "TZ", "LANG",
	"GOFLAGS", "GOPROXY", "GOSUMDB", "GOTOOLCHAIN", "GOENV",
	"GOCACHE", "GOMODCACHE", "GOPATH", "CGO_ENABLED",
}

// Request is one authorized local execution.
type Request struct {
	Argv     []string
	Workdir  string
	Timeout  time.Duration
	MaxOut   int64
	ExtraEnv map[string]string
}

// Run executes req and returns its provenance record. A nonzero exit code
// is data (recorded, nil error); startup, timeout, and bound failures
// return errors.
func Run(req Request) (domain.ExecRecord, error) {
	rec := domain.ExecRecord{Command: req.Argv, Workdir: req.Workdir, StartedAt: time.Now().UTC()}
	if len(req.Argv) == 0 {
		return rec, fmt.Errorf("exec: empty argv")
	}
	if req.Workdir == "" {
		return rec, fmt.Errorf("exec: empty workdir")
	}
	bin, err := exec.LookPath(req.Argv[0])
	if err != nil {
		return rec, fmt.Errorf("exec: resolve %s: %w", req.Argv[0], err)
	}
	raw, err := os.ReadFile(bin)
	if err != nil {
		return rec, fmt.Errorf("exec: hash %s: %w", bin, err)
	}
	sum := sha256.Sum256(raw)
	rec.BinaryHash = "sha256:" + hex.EncodeToString(sum[:])
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	maxOut := req.MaxOut
	if maxOut <= 0 {
		maxOut = DefaultMaxOutput
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, req.Argv[1:]...)
	cmd.Dir = req.Workdir
	cmd.Env = buildEnv(req.ExtraEnv)
	var out bytes.Buffer
	cmd.Stdout = &capWriter{w: &out, n: maxOut, rec: &rec}
	cmd.Stderr = &capWriter{w: &out, n: maxOut, rec: &rec}
	err = cmd.Run()
	sumOut := sha256.Sum256(out.Bytes())
	rec.OutputSHA = "sha256:" + hex.EncodeToString(sumOut[:])
	rec.Output = out.String()
	if ctx.Err() == context.DeadlineExceeded {
		return rec, fmt.Errorf("exec: timeout after %s: %s", timeout, req.Argv[0])
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			rec.ExitCode = ee.ExitCode()
			return rec, nil
		}
		return rec, fmt.Errorf("exec: %w", err)
	}
	return rec, nil
}

func buildEnv(extra map[string]string) []string {
	keep := map[string]bool{}
	for _, k := range passEnv {
		keep[k] = true
	}
	var env []string
	for _, kv := range os.Environ() {
		if i := indexByte(kv, '='); i > 0 && keep[kv[:i]] {
			env = append(env, kv)
		}
	}
	// Forced closed values, mirroring Studio's sandbox runner.
	env = append(env, "GOPROXY=off", "GOFLAGS=-mod=readonly", "CGO_ENABLED=0")
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	return env
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

type capWriter struct {
	w   *bytes.Buffer
	n   int64
	rec *domain.ExecRecord
}

func (c *capWriter) Write(p []byte) (int, error) {
	if int64(c.w.Len()) >= c.n {
		c.rec.Truncated = true
		return len(p), nil
	}
	room := c.n - int64(c.w.Len())
	if int64(len(p)) > room {
		c.w.Write(p[:room])
		c.rec.Truncated = true
		return len(p), nil
	}
	return c.w.Write(p)
}
