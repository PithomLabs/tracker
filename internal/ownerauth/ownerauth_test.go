package ownerauth

import (
	"strings"
	"testing"
)

func TestVerifyRejectsZeroGrant(t *testing.T) {
	if err := Verify(Grant{}, OpFingerprint("/r", "approve-baseline", "d", "v1", "")); err == nil {
		t.Fatal("zero grant must fail")
	}
}

func TestVerifyBindsExactOp(t *testing.T) {
	ok := OpFingerprint("/r", "approve-baseline", "demo", "v1", "")
	g := TestGrant(ok)
	if err := Verify(g, ok); err != nil {
		t.Fatalf("exact grant must verify: %v", err)
	}
	for _, other := range []string{
		OpFingerprint("/r", "approve-baseline", "demo", "v2", ""),
		OpFingerprint("/r", "accept-item", "demo", "v1", ""),
		OpFingerprint("/other", "approve-baseline", "demo", "v1", ""),
	} {
		if err := Verify(g, other); err == nil {
			t.Fatalf("cross-op/cross-target/cross-root grant must fail: %s", Short(other))
		}
	}
}

func TestConfirmRefusesNonTerminal(t *testing.T) {
	// In `go test`, stdin is not an interactive terminal (pipe, file,
	// or /dev/null): the checkpoint must refuse without blocking.
	var sb strings.Builder
	if _, err := ConfirmInteractive(&sb, "test op", OpFingerprint("/r", "op", "", "", "")); err == nil {
		t.Fatal("non-terminal checkpoint must refuse")
	}
}

func TestShort(t *testing.T) {
	if Short("abcdef0123456789") != "abcdef012345" || Short("ab") != "ab" {
		t.Fatal("bad Short")
	}
}

func TestConfirmTextRefusesNonTerminal(t *testing.T) {
	var sb strings.Builder
	if err := ConfirmText(&sb, "Type X", "X"); err == nil {
		t.Fatal("non-terminal typed confirmation must refuse")
	}
}
