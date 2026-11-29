package main

import (
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/mcp"
)

// TestForbiddenSurface enumerates the CLI and MCP surfaces and asserts no
// direct edit/update/delete/rewrite/auto-approve operation exists outside
// the owner-gated allowlist.
func TestForbiddenSurface(t *testing.T) {
	allowed := map[string]bool{
		"resolve-proposal": true, "approve-baseline": true, "reject-baseline": true,
		"accept-item": true, "adopt-draft": true, "assess": true,
		"reset":          true, // owner-gated, backup-mandatory; "reset" trips the deny-word,
		"update-sources": true, // owner-gated; "update" trips the deny-word
	}
	deny := []string{"edit", "update", "delete", "remove", "rewrite", "force", "auto-approve", "auto-accept", "auto-amend", "purge", "reset"}
	for _, c := range commands {
		if allowed[c.name] {
			continue
		}
		for _, d := range deny {
			if strings.Contains(c.name, d) {
				t.Fatalf("forbidden CLI surface: %s", c.name)
			}
		}
	}
	tools := []string{
		mcp.ToolRegisterSession, mcp.ToolGetContext, mcp.ToolGetPrompt,
		mcp.ToolPutReport, mcp.ToolProposeScope, mcp.ToolPutCompletion,
		mcp.ToolGetAssessment, mcp.ToolGetQueue,
	}
	for _, name := range tools {
		for _, d := range deny {
			if strings.Contains(name, d) {
				t.Fatalf("forbidden MCP surface: %s", name)
			}
		}
	}
}
