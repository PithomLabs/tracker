// Package mcp exposes Tracker's service operations as MCP tools for
// compatible coding agents. It mirrors the framework's transport/mcp
// shape: typed args, one tool per operation, same service underneath.
package mcp

import (
	"context"
	"encoding/json"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/service"
)

// ServerName identifies this tool set to clients.
const ServerName = "tracker"

// Tool names served by this adapter.
const (
	ToolRegisterSession = "tracker_register_session"
	ToolGetContext      = "tracker_get_context"
	ToolGetPrompt       = "tracker_get_prompt"
	ToolPutReport       = "tracker_put_report"
	ToolProposeScope    = "tracker_propose_scope"
	ToolPutCompletion   = "tracker_put_completion"
	ToolGetAssessment   = "tracker_get_assessment"
	ToolGetQueue        = "tracker_get_queue"
)

type registerArgs struct {
	Credential string `json:"credential"`
	Agent      string `json:"agent"`
	Project    string `json:"project"`
	Task       string `json:"task"`
	Key        string `json:"key,omitempty"`
}

type contextArgs struct {
	Credential string `json:"credential"`
	Project    string `json:"project"`
	Task       string `json:"task"`
}

type promptArgs struct {
	Credential string `json:"credential"`
	Project    string `json:"project"`
	Task       string `json:"task"`
	Context    string `json:"context"`
}

type reportArgs struct {
	Credential string           `json:"credential"`
	Session    string           `json:"session"`
	Kind       string           `json:"kind"`
	Body       string           `json:"body,omitempty"`
	Files      []string         `json:"files,omitempty"`
	Test       *testEvidenceArg `json:"test,omitempty"`
	Context    string           `json:"context"`
	Project    string           `json:"project"`
	Key        string           `json:"key,omitempty"`
}

type testEvidenceArg struct {
	Command  string `json:"command"`
	ExitCode int    `json:"exit_code"`
	Output   string `json:"output,omitempty"`
	Suite    string `json:"suite,omitempty"`
}

// Protocol contract (POC, F-08): MCP accepts note-only scope proposals.
// Structured amendments are CLI-only by explicit decision (see handleScope).
type scopeArgs struct {
	Credential string `json:"credential"`
	Session    string `json:"session"`
	Body       string `json:"body"`
	Context    string `json:"context"`
	Project    string `json:"project"`
	Key        string `json:"key,omitempty"`
}

type completionArgs struct {
	Credential string `json:"credential"`
	Session    string `json:"session"`
	Body       string `json:"body"`
	Context    string `json:"context"`
	Project    string `json:"project"`
	Key        string `json:"key,omitempty"`
}

type assessmentArgs struct {
	Credential string `json:"credential"`
	Project    string `json:"project"`
	Task       string `json:"task,omitempty"`
}

type queueArgs struct {
	Credential string `json:"credential"`
	Project    string `json:"project"`
}

// Adapter holds the service for testable tool handlers.
type Adapter struct {
	svc *service.Service
}

// NewAdapter builds an adapter over svc.
func NewAdapter(svc *service.Service) *Adapter { return &Adapter{svc: svc} }

func (a *Adapter) check(cred string) error { return a.svc.CheckCredential(cred) }

// NewServer builds the MCP tool set over svc.
func NewServer(svc *service.Service) *sdk.Server {
	a := NewAdapter(svc)
	server := sdk.NewServer(&sdk.Implementation{Name: ServerName, Version: "0.1.0"}, nil)
	sdk.AddTool(server, &sdk.Tool{Name: ToolRegisterSession, Description: "Register an agent work session."},
		func(_ context.Context, _ *sdk.CallToolRequest, args registerArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.RegisterSession(args.Agent, args.Project, args.Task, args.Key)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolGetContext, Description: "Fetch task context."},
		func(_ context.Context, _ *sdk.CallToolRequest, args contextArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.GetContext(args.Project, args.Task)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolGetPrompt, Description: "Fetch or assemble the task prompt."},
		func(_ context.Context, _ *sdk.CallToolRequest, args promptArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.GetPrompt(args.Project, args.Task, args.Context)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolPutReport, Description: "Append an agent report (plan/progress/files/tests/blockers/findings)."},
		func(_ context.Context, _ *sdk.CallToolRequest, args reportArgs) (*sdk.CallToolResult, any, error) {
			out, err := a.putReport(args)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolProposeScope, Description: "Propose a scope change (never self-approved)."},
		func(_ context.Context, _ *sdk.CallToolRequest, args scopeArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.PutReport(service.ReportInput{Project: args.Project, Session: args.Session, Kind: domain.ReportScope, Body: args.Body, ContextID: args.Context, Key: args.Key})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolPutCompletion, Description: "Report completion (a claim until verified)."},
		func(_ context.Context, _ *sdk.CallToolRequest, args completionArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.PutReport(service.ReportInput{Project: args.Project, Session: args.Session, Kind: domain.ReportCompletion, Body: args.Body, ContextID: args.Context, Key: args.Key})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolGetAssessment, Description: "Fetch the latest assessment."},
		func(_ context.Context, _ *sdk.CallToolRequest, args assessmentArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.svc.GetAssessment(args.Project, args.Task)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	sdk.AddTool(server, &sdk.Tool{Name: ToolGetQueue, Description: "Fetch the dependency-aware work queue."},
		func(_ context.Context, _ *sdk.CallToolRequest, args queueArgs) (*sdk.CallToolResult, any, error) {
			if err := a.check(args.Credential); err != nil {
				return nil, nil, err
			}
			out, err := a.GetQueue(args.Credential, args.Project)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)
		})
	return server
}

// GetQueue serves tracker_get_queue; exported for parity testing.
func (a *Adapter) GetQueue(credential, project string) (*service.QueueResult, error) {
	if err := a.check(credential); err != nil {
		return nil, err
	}
	return a.svc.Queue(project)
}

func (a *Adapter) putReport(args reportArgs) (*domain.Report, error) {
	if err := a.check(args.Credential); err != nil {
		return nil, err
	}
	var test *domain.TestEvidence
	if args.Test != nil {
		test = &domain.TestEvidence{Command: args.Test.Command, ExitCode: args.Test.ExitCode, Output: args.Test.Output, Suite: args.Test.Suite}
	}
	return a.svc.PutReport(service.ReportInput{Project: args.Project, Session: args.Session, Kind: args.Kind, Body: args.Body, Files: args.Files, Test: test, ContextID: args.Context, Key: args.Key})
}

func jsonResult(v any) (*sdk.CallToolResult, any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}}, nil, nil
}
