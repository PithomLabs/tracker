// Command tracker is the canonical operational interface for coding agents.
// Every subcommand calls the shared service layer; usage: tracker <cmd> [flags].
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/ownerauth"
	"github.com/PithomLabs/tracker/internal/service"
)

const version = "0.1.0"

type command struct {
	name  string
	short string
	run   func(root string, args []string) error
}

var commands = []command{
	{"version", "print version", runVersion},
	{"init", "initialize a tracker root with a local credential", runInit},
	{"discover", "discover configured repositories and print git state", runDiscover},
	{"harvest", "preview a project's harvested roadmap draft (no save)", runHarvest},
	{"import-roadmap", "import a project's roadmap as a proposed baseline", runImportRoadmap},
	{"approve-baseline", "mark a baseline version approved (owner action)", runApproveBaseline},
	{"reject-baseline", "mark a baseline version rejected (owner action)", runRejectBaseline},
	{"evidence", "show independently observed evidence for a project", runEvidence},
	{"register-session", "register an agent work session", runRegisterSession},
	{"get-context", "fetch task context", runGetContext},
	{"get-prompt", "fetch or assemble the task prompt", runGetPrompt},
	{"put-plan", "report an implementation plan", putCommand(domain.ReportPlan)},
	{"put-progress", "report progress", putCommand(domain.ReportProgress)},
	{"put-files", "report changed files", runPutFiles},
	{"put-tests", "report test results", runPutTests},
	{"put-blockers", "report blockers", putCommand(domain.ReportBlockers)},
	{"put-findings", "report findings", putCommand(domain.ReportFindings)},
	{"propose-scope", "propose a scope change", runProposeScope},
	{"resolve-proposal", "decide a scope proposal (owner action)", runResolveProposal},
	{"ledger-verify", "verify a project's hash chain", runLedgerVerify},
	{"ledger-head", "show head sequence and governance revision", runLedgerHead},
	{"ledger-log", "show recent ledger events", runLedgerLog},
	{"rebuild", "regenerate derived projections", runRebuild},
	{"migrate-ledger", "import legacy records as genesis events (dry-run default)", runMigrateLedger},
	{"put-completion", "report completion (claim only)", putCommand(domain.ReportCompletion)},
	{"get-assessment", "fetch the latest assessment", runGetAssessment},
	{"queue", "show the dependency-aware work queue", runQueue},
	{"release", "write tracker-release.json binding for a built binary", runRelease},
	{"verify-release", "verify release binding digests", runVerifyRelease},
	{"assess", "reconcile a project and persist the assessment", runAssess},
	{"accept-item", "record owner acceptance for one task", runAcceptItem},
	{"sprite-build", "build the digest-pinned Sprite artifact", runSpriteBuild},
	{"sprite-run", "execute the Sprite handler against a bundle dir", runSpriteRun},
	{"sprite-demo", "run the provision/transfer/invoke/retire lane", runSpriteDemo},
	{"probe", "inspect a folder and draft a project manifest (no adopt)", runProbe},
	{"adopt-draft", "validate and adopt a probe draft (owner action)", runAdoptDraft},
	{"serve", "serve the HTTP API and dashboard", runServe},
	{"mcp-serve", "serve the MCP tools over stdio", runMCPServe},
	{"backup", "archive one project's state (read-only)", runBackup},
	{"reset", "delete one project's state after backup (owner action)", runReset},
	{"update-sources", "update a project's roadmap sources (owner action)", runUpdateSources},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tracker:", err)
		os.Exit(1)
	}
}

// globals holds global flags parsed out of args.
type globals struct {
	root string
	cred string
}

// extractGlobals pulls --root DIR and --credential TOK out of args.
func extractGlobals(args []string) (globals, []string) {
	g := globals{root: "."}
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if (a == "--root" || a == "--credential") && i+1 < len(args) {
			if a == "--root" {
				g.root = args[i+1]
			} else {
				g.cred = args[i+1]
			}
			i++
			continue
		}
		if strings.HasPrefix(a, "--root=") {
			g.root = strings.TrimPrefix(a, "--root=")
			continue
		}
		if strings.HasPrefix(a, "--credential=") {
			g.cred = strings.TrimPrefix(a, "--credential=")
			continue
		}
		rest = append(rest, a)
	}
	return g, rest
}

func run(args []string) error {
	g, rest := extractGlobals(args)
	if len(rest) == 0 {
		usage()
		return fmt.Errorf("missing command")
	}
	for _, c := range commands {
		if c.name == rest[0] {
			if c.name != "version" && c.name != "init" {
				currentCred = g.credential()
			}
			return c.run(g.root, rest[1:])
		}
	}
	usage()
	return fmt.Errorf("unknown command %q", rest[0])
}

// credential resolves --credential, else TRACKER_CREDENTIAL.
func (g globals) credential() string {
	if g.cred != "" {
		return g.cred
	}
	return os.Getenv("TRACKER_CREDENTIAL")
}

// currentCred is set by dispatch for authed commands.
var currentCred string

// ownerCheckpoint runs the interactive human checkpoint for one owner
// operation and returns the grant the service will verify. It fails
// closed for any non-interactive invocation (pipes, CI, agents).
func ownerCheckpoint(root, op, project, target, params, spec string) (ownerauth.Grant, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return ownerauth.Grant{}, err
	}
	fp := ownerauth.OpFingerprint(abs, op, project, target, params)
	return ownerauth.ConfirmInteractive(os.Stderr, spec, fp)
}

// authed opens the service and verifies the credential uniformly.
func authed(root string) (*service.Service, error) {
	svc, err := service.Open(root)
	if err != nil {
		return nil, err
	}
	if err := svc.CheckCredential(currentCred); err != nil {
		return nil, err
	}
	return svc, nil
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: tracker [--root DIR] <command> [flags]")
	for _, c := range commands {
		fmt.Fprintf(os.Stderr, "  %-10s %s\n", c.name, c.short)
	}
}

func runVersion(_ string, args []string) error {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	fmt.Println("tracker", version)
	return nil
}

func runInit(root string, args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	token, err := service.InitRoot(root)
	if err != nil {
		return err
	}
	fmt.Println("initialized", root)
	fmt.Println("TRACKER_CREDENTIAL=" + token)
	fmt.Println("save this token: it is shown only once")
	return nil
}

func runDiscover(root string, args []string) error {
	fs := flag.NewFlagSet("discover", flag.ContinueOnError)
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	states, err := svc.Discover()
	if err != nil {
		return err
	}
	return printStates(*format, states)
}
