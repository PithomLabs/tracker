package ledger

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// TestMultiProcessAppend spawns independent OS processes appending to one
// ledger, exercising the real cross-process flock path (goroutines alone
// would share the in-process mutex). Each child appends M events with
// distinct idempotency keys; the parent asserts exact-once presence,
// dense sequences, a verifying chain, and the expected head.
func TestMultiProcessAppend(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("flock unavailable: multi-process append test not run (linux-only)")
	}
	dir := t.TempDir()
	const procs, perProc = 8, 5
	want := procs * perProc
	type result struct {
		err    error
		output string
	}
	done := make(chan result, procs)
	for p := 0; p < procs; p++ {
		go func(p int) {
			cmd := exec.Command(os.Args[0], "-test.run", "TestMultiProcessHelper")
			cmd.Env = append(os.Environ(),
				"TRK_MP_HELPER=1",
				fmt.Sprintf("TRK_MP_DIR=%s", dir),
				fmt.Sprintf("TRK_MP_ID=%d", p),
				fmt.Sprintf("TRK_MP_N=%d", perProc),
			)
			out, err := cmd.CombinedOutput()
			done <- result{err, string(out)}
		}(p)
	}
	for p := 0; p < procs; p++ {
		r := <-done
		if r.err != nil {
			t.Fatalf("child failed: %v\n%s", r.err, r.output)
		}
	}
	l, err := Open(dir, "mp")
	if err != nil {
		t.Fatal(err)
	}
	events, err := l.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != want {
		t.Fatalf("events = %d, want %d (lost or duplicated)", len(events), want)
	}
	seenKey := map[string]bool{}
	seenID := map[string]bool{}
	for i := range events {
		e := &events[i]
		if e.Sequence != i+1 {
			t.Fatalf("sequence gap at %d: %+v", i, e)
		}
		if seenID[e.EventID] {
			t.Fatalf("duplicate id %s", e.EventID)
		}
		seenID[e.EventID] = true
		if seenKey[e.IdempotencyKey] {
			t.Fatalf("duplicate key %s", e.IdempotencyKey)
		}
		seenKey[e.IdempotencyKey] = true
		if e.Payload == nil || len(e.Payload) == 0 {
			t.Fatalf("seq %d: empty payload (truncated?)", e.Sequence)
		}
	}
	if err := l.Verify(); err != nil {
		t.Fatal(err)
	}
	seq, gov, err := l.Head()
	if err != nil || seq != want || gov != 0 {
		t.Fatalf("head = %d/%d, %v", seq, gov, err)
	}
	keys := make([]string, 0, len(seenKey))
	for k := range seenKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for p := 0; p < procs; p++ {
		for i := 0; i < perProc; i++ {
			want := fmt.Sprintf("mp-%d-%d", p, i)
			if !seenKey[want] {
				t.Fatalf("missing key %s", want)
			}
		}
	}
	_ = keys
}

// TestMultiProcessHelper is not a real test: child processes re-enter the
// test binary through it (TRK_MP_HELPER=1) and append their share.
func TestMultiProcessHelper(t *testing.T) {
	if os.Getenv("TRK_MP_HELPER") != "1" {
		return
	}
	dir := os.Getenv("TRK_MP_DIR")
	id := os.Getenv("TRK_MP_ID")
	n := 0
	fmt.Sscanf(os.Getenv("TRK_MP_N"), "%d", &n)
	l, err := Open(dir, "mp")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("mp-%s-%d", id, i)
		if _, err := l.Append(Input{
			ProjectID: "mp", EventType: AgentProgressSubmitted, Actor: ActorAgent,
			AgentSessionID: "mp-" + id, TaskID: "T-MP", IdempotencyKey: key,
			Payload: AgentProgressSubmittedPayload{Claim: ClaimPayload{Session: "mp-" + id, Task: "T-MP", Body: strings.Repeat("x", 200)}},
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	os.Exit(0)
}
