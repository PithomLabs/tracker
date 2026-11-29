package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/service"
)

// readBody resolves --body TEXT, --file PATH, or stdin ("-" or neither).
func readBody(body, file string, args []string) (string, error) {
	if body != "" {
		return body, nil
	}
	path := file
	if path == "" {
		if len(args) > 0 && args[0] != "-" {
			return "", fmt.Errorf("provide --body, --file, or - for stdin")
		}
		path = "-"
	}
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func runRegisterSession(root string, args []string) error {
	fs := flag.NewFlagSet("register-session", flag.ContinueOnError)
	agent := fs.String("agent", "", "agent identity")
	project := fs.String("project", "", "project name")
	task := fs.String("task", "", "task item ID")
	key := fs.String("key", "", "idempotency key (optional)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	ses, err := svc.RegisterSession(*agent, *project, *task, *key)
	if err != nil {
		return err
	}
	return printJSON(ses)
}

func runGetContext(root string, args []string) error {
	fs := flag.NewFlagSet("get-context", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	task := fs.String("task", "", "task item ID")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	ctx, err := svc.GetContext(*project, *task)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(ctx)
	}
	fmt.Printf("task %s: %s\nbaseline %s (%s) policy %s\n", ctx.Item.ID, ctx.Item.Title, ctx.Baseline, ctx.BaselineStatus, ctx.Policy)
	fmt.Printf("criteria: %d depends: %d blockers: %d proposals: %d\n",
		len(ctx.Item.Criteria), len(ctx.Depends), len(ctx.OpenBlockers), len(ctx.OpenProposals))
	for _, r := range ctx.Repos {
		fmt.Printf("repo %s %s %s\n", r.Repo, r.Branch, short(r.HEAD))
	}
	return nil
}

func runGetPrompt(root string, args []string) error {
	fs := flag.NewFlagSet("get-prompt", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	task := fs.String("task", "", "task item ID")
	contextID := fs.String("context", "", "context snapshot ID (required unless --id)")
	id := fs.String("id", "", "fetch stored prompt by ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	if *id != "" {
		rec, err := svc.GetPromptByID(*id)
		if err != nil {
			return err
		}
		fmt.Println(rec.Body)
		return nil
	}
	if *project == "" || *task == "" || *contextID == "" {
		return fmt.Errorf("get-prompt: --project, --task and --context required (or --id)")
	}
	rec, err := svc.GetPrompt(*project, *task, *contextID)
	if err != nil {
		return err
	}
	fmt.Printf("# stored %s sha=%s policy=%s baseline=%s\n\n", rec.ID, rec.SHA256, rec.Policy, rec.RoadmapBase)
	fmt.Println(rec.Body)
	return nil
}

func putCommand(kind string) func(string, []string) error {
	return func(root string, args []string) error {
		fs := flag.NewFlagSet("put-"+kind, flag.ContinueOnError)
		session := fs.String("session", "", "session ID")
		project := fs.String("project", "", "project name")
		key := fs.String("key", "", "idempotency key (optional)")
		body := fs.String("body", "", "report body")
		file := fs.String("file", "", "report body file")
		contextID := fs.String("context", "", "context snapshot ID (required)")
		if err := fs.Parse(args); err != nil {
			return err
		}
		text, err := readBody(*body, *file, fs.Args())
		if err != nil {
			return err
		}
		svc, err := authed(root)
		if err != nil {
			return err
		}
		rep, err := svc.PutReport(service.ReportInput{Project: *project, Session: *session, Kind: kind, Body: text, ContextID: *contextID, Key: *key})
		if err != nil {
			return err
		}
		return printJSON(rep)
	}
}

func runPutFiles(root string, args []string) error {
	fs := flag.NewFlagSet("put-files", flag.ContinueOnError)
	session := fs.String("session", "", "session ID")
	files := fs.String("files", "", "comma-separated paths")
	project := fs.String("project", "", "project name")
	key := fs.String("key", "", "idempotency key (optional)")
	note := fs.String("note", "", "optional note")
	contextID := fs.String("context", "", "context snapshot ID (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var list []string
	for _, f := range strings.Split(*files, ",") {
		if f = strings.TrimSpace(f); f != "" {
			list = append(list, f)
		}
	}
	if len(list) == 0 {
		return fmt.Errorf("put-files: --files required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	rep, err := svc.PutReport(service.ReportInput{Project: *project, Session: *session, Kind: domain.ReportFiles, Body: *note, Files: list, ContextID: *contextID, Key: *key})
	if err != nil {
		return err
	}
	return printJSON(rep)
}

func runPutTests(root string, args []string) error {
	fs := flag.NewFlagSet("put-tests", flag.ContinueOnError)
	session := fs.String("session", "", "session ID")
	command := fs.String("command", "", "test command")
	exit := fs.String("exit", "", "exit code")
	output := fs.String("output", "", "output text, @file, or - for stdin")
	suite := fs.String("suite", "", "suite name")
	project := fs.String("project", "", "project name")
	key := fs.String("key", "", "idempotency key (optional)")
	contextID := fs.String("context", "", "context snapshot ID (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *command == "" || *exit == "" {
		return fmt.Errorf("put-tests: --command and --exit required")
	}
	code, err := strconv.Atoi(*exit)
	if err != nil {
		return fmt.Errorf("put-tests: bad --exit: %w", err)
	}
	var out string
	switch {
	case *output == "" || *output == "-":
		if *output == "-" {
			raw, err := io.ReadAll(os.Stdin)
			if err != nil {
				return err
			}
			out = string(raw)
		}
	case strings.HasPrefix(*output, "@"):
		raw, err := os.ReadFile(strings.TrimPrefix(*output, "@"))
		if err != nil {
			return err
		}
		out = string(raw)
	default:
		out = *output
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	rep, err := svc.PutReport(service.ReportInput{Project: *project, Session: *session, Kind: domain.ReportTests,
		Test: &domain.TestEvidence{Command: *command, ExitCode: code, Output: out, Suite: *suite}, ContextID: *contextID, Key: *key})
	if err != nil {
		return err
	}
	return printJSON(rep)
}

func runGetAssessment(root string, args []string) error {
	fs := flag.NewFlagSet("get-assessment", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	task := fs.String("task", "", "task item ID (optional)")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	a, err := svc.GetAssessment(*project, *task)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(a)
	}
	fmt.Printf("assessment %s project %s baseline %s\n", a.ID, a.Project, a.Baseline)
	for _, it := range a.Items {
		fmt.Printf("  %-28s %s\n", it.ItemID, it.Status)
	}
	for _, u := range a.Unmapped {
		fmt.Printf("  unmapped: %s\n", u)
	}
	return nil
}

func jsonUnmarshal(raw []byte, v any) error {
	return json.Unmarshal(raw, v)
}

func printJSON(v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(raw))
	return nil
}
