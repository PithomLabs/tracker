package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/PithomLabs/tracker/internal/service"
)

func svcReportInput(project, session, body, contextID, key string, amend json.RawMessage) service.ReportInput {
	return service.ReportInput{Project: project, Session: session, Kind: "scope-proposal", Body: body, ContextID: contextID, Key: key, Amendment: amend}
}

func runProposeScope(root string, args []string) error {
	fs := flag.NewFlagSet("propose-scope", flag.ContinueOnError)
	session := fs.String("session", "", "session ID")
	project := fs.String("project", "", "project name")
	key := fs.String("key", "", "idempotency key (optional)")
	body := fs.String("body", "", "proposal body")
	file := fs.String("file", "", "proposal body file")
	amend := fs.String("amendment", "", "structured amendment: JSON or @file")
	contextID := fs.String("context", "", "context snapshot ID (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	text, err := readBody(*body, *file, fs.Args())
	if err != nil {
		return err
	}
	var amendRaw json.RawMessage
	if *amend != "" {
		raw := *amend
		if strings.HasPrefix(raw, "@") {
			b, err := os.ReadFile(strings.TrimPrefix(raw, "@"))
			if err != nil {
				return err
			}
			raw = string(b)
		}
		amendRaw = json.RawMessage(raw)
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	rep, err := svc.PutReport(svcReportInput(*project, *session, text, *contextID, *key, amendRaw))
	if err != nil {
		return err
	}
	return printJSON(rep)
}

func runResolveProposal(root string, args []string) error {
	fs := flag.NewFlagSet("resolve-proposal", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	proposal := fs.String("proposal", "", "proposal report ID")
	decision := fs.String("decision", "", "accept|reject|defer")
	reason := fs.String("reason", "", "reason")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" || *proposal == "" || *decision == "" {
		return fmt.Errorf("resolve-proposal: --project, --proposal and --decision required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "resolve-proposal", *project, *proposal, *decision+"\x00"+*reason,
		fmt.Sprintf("resolve proposal %s for project %s as %s (reason: %s)", *proposal, *project, *decision, *reason))
	if err != nil {
		return err
	}
	res, err := svc.ResolveProposal(*project, *proposal, *decision, *reason, grant)
	if err != nil {
		return err
	}
	return printJSON(res)
}
