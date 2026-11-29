// Package ownerauth implements Tracker's POC human-checkpoint boundary
// for owner-only operations (F-01, POC scope).
//
// An owner-only operation requires a Grant: proof that a human
// completed an interactive checkpoint for one exact operation. The CLI
// mints grants only through ConfirmInteractive, which fails closed
// unless stdin is a terminal and the operator types the confirmation
// for the displayed operation fingerprint. Service-layer privileged
// methods verify the grant against the fingerprint they compute
// themselves, so direct invocation without a grant fails too.
//
// HONEST LIMITATION (POC scope, documented per owner decision): this
// is a practice control, not a cryptographic boundary. A malicious
// same-UID process can drive a pty, call TestGrant-equivalent
// in-process constructors, or edit local files; nothing here stops
// that. What it stops is the demonstrated failure: agents and
// scripts performing owner acts non-interactively through the normal
// CLI with the shared agent credential. Production owner authority
// (hardware-backed or OS-mediated user-presence signatures) is
// specified in plans/prompt5.1_plan.md D1 and explicitly deferred.
package ownerauth

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// Grant proves a human completed the interactive checkpoint for the
// operation identified by its fingerprint. The zero Grant is invalid.
// Valid grants are minted only by ConfirmInteractive (humans) and
// TestGrant (tests on throwaway roots); there is no other constructor.
type Grant struct {
	fingerprint string
	confirmed   bool
}

// OpFingerprint derives the canonical fingerprint binding a grant to
// one exact operation. The root element binds the grant to one root,
// so a grant minted for a throwaway test root never verifies against
// the live root (and vice versa).
func OpFingerprint(root, op, project, target, params string) string {
	sum := sha256.Sum256([]byte(strings.Join(
		[]string{"tracker-owner-v1", root, op, project, target, params}, "\x00")))
	return hex.EncodeToString(sum[:])
}

// Short returns the human-confirmable prefix of a fingerprint.
func Short(fp string) string {
	if len(fp) > 12 {
		return fp[:12]
	}
	return fp
}

// ConfirmInteractive runs the human checkpoint: it requires stdin to
// be a terminal, describes the operation, and requires the operator
// to type the confirmation for the displayed fingerprint. Prompts go
// to w (the CLI passes os.Stderr); the confirmation is always read
// from os.Stdin, never from flags, argv, or the environment.
func ConfirmInteractive(w io.Writer, spec, fingerprint string) (Grant, error) {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return Grant{}, fmt.Errorf("owner action refused: cannot inspect stdin: %w", err)
	}
	if fi.Mode()&os.ModeCharDevice == 0 {
		return Grant{}, fmt.Errorf("owner action requires an interactive human checkpoint (stdin is not a terminal); refusing")
	}
	fmt.Fprintf(w, "OWNER ACTION — human confirmation required\n  %s\n", spec)
	fmt.Fprintf(w, "  fingerprint: %s\n", Short(fingerprint))
	fmt.Fprintf(w, "Type: confirm %s\n> ", Short(fingerprint))
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return Grant{}, fmt.Errorf("owner action refused: cannot read confirmation: %w", err)
	}
	if strings.TrimSpace(line) != "confirm "+Short(fingerprint) {
		return Grant{}, fmt.Errorf("owner action refused: confirmation mismatch")
	}
	return Grant{fingerprint: fingerprint, confirmed: true}, nil
}

// ConfirmText requires an interactive terminal on stdin and an exactly
// matching typed line (used for project-name and danger confirmations
// alongside the fingerprint ceremony).
func ConfirmText(w io.Writer, prompt, want string) error {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return fmt.Errorf("owner action refused: cannot inspect stdin: %w", err)
	}
	if fi.Mode()&os.ModeCharDevice == 0 {
		return fmt.Errorf("owner action requires an interactive human checkpoint (stdin is not a terminal); refusing")
	}
	fmt.Fprintf(w, "%s\n> ", prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return fmt.Errorf("owner action refused: cannot read confirmation: %w", err)
	}
	if strings.TrimSpace(line) != want {
		return fmt.Errorf("owner action refused: confirmation mismatch")
	}
	return nil
}

// Verify rejects zero, unconfirmed, or mismatched grants. Every
// privileged service method calls it against the fingerprint it
// computes itself; caller-supplied actor strings are never consulted.
func Verify(g Grant, expected string) error {
	if !g.confirmed || g.fingerprint == "" {
		return fmt.Errorf("owner authorization required: this operation needs a human checkpoint grant")
	}
	if subtle.ConstantTimeCompare([]byte(g.fingerprint), []byte(expected)) != 1 {
		return fmt.Errorf("owner grant does not match this exact operation")
	}
	return nil
}

// TestGrant mints a valid grant without the interactive ceremony, for
// tests on throwaway roots only. It takes the ALREADY-KNOWN expected
// fingerprint (computed identically to the service), so tests still
// prove exact-op binding: a grant for another operation fails Verify.
// No CLI, HTTP, or MCP path exposes this constructor.
func TestGrant(fingerprint string) Grant {
	return Grant{fingerprint: fingerprint, confirmed: true}
}
