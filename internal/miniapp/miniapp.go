// Package miniapp is the thin Miniapp boundary: the ONLY Tracker package
// importing the framework. It maps service operations to Miniapp tools and
// registers them with a release envelope. Core service signatures never
// take or return framework types.
package miniapp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/PithomLabs/miniapp/contract"
	"github.com/PithomLabs/miniapp/registry"

	"github.com/PithomLabs/tracker/internal/service"
)

// Build identifies this adapter implementation to the registry.
const Build = "tracker-adapter-0.2.0"

// Tool names, matching miniapp.json.
const (
	ToolGetContext    = "tracker.get_context"
	ToolGetPrompt     = "tracker.get_prompt"
	ToolGetAssessment = "tracker.get_assessment"
	ToolAssessBundle  = "tracker.assess_bundle"
)

// Profile documents bound by digest in miniapp.json (ADR-009 A4 pattern).
const (
	LocalProfileDoc  = `{"name":"local","placement":"local","substrate":"go"}`
	SpriteProfileDoc = `{"name":"sprite","placement":"sprite","substrate":"go"}`
)

// LoadManifest reads and parses root/miniapp.json.
func LoadManifest(root string) (*contract.MiniappManifest, error) {
	raw, err := os.ReadFile(filepath.Join(root, "miniapp.json"))
	if err != nil {
		return nil, err
	}
	var m contract.MiniappManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("miniapp: parse manifest: %w", err)
	}
	return &m, nil
}

// ValidateManifest runs structural framework validation.
func ValidateManifest(m *contract.MiniappManifest) error {
	return m.Validate()
}

type contextIn struct {
	Project string `json:"project"`
	Task    string `json:"task"`
}

type promptIn struct {
	Project string `json:"project"`
	Task    string `json:"task"`
	Context string `json:"context"`
}

type assessmentIn struct {
	Project string `json:"project"`
	Task    string `json:"task,omitempty"`
}

// Bindings maps manifest tools to service operations. In-process callers
// are trusted post-admission; external authorization is enforced by the
// hosting registry's admission, not re-implemented here.
func Bindings(svc *service.Service) map[string]registry.ToolFunc {
	call := func(fn func(json.RawMessage) (any, error)) registry.ToolFunc {
		return func(_ context.Context, c registry.ToolCall) (json.RawMessage, error) {
			out, err := fn(c.Input)
			if err != nil {
				return nil, err
			}
			return json.Marshal(out)
		}
	}
	return map[string]registry.ToolFunc{
		ToolGetContext: call(func(raw json.RawMessage) (any, error) {
			var in contextIn
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
			return svc.GetContext(in.Project, in.Task)
		}),
		ToolGetPrompt: call(func(raw json.RawMessage) (any, error) {
			var in promptIn
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
			return svc.GetPrompt(in.Project, in.Task, in.Context)
		}),
		ToolGetAssessment: call(func(raw json.RawMessage) (any, error) {
			var in assessmentIn
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
			return svc.GetAssessment(in.Project, in.Task)
		}),
		ToolAssessBundle: call(func(raw json.RawMessage) (any, error) {
			var in struct {
				Bundle json.RawMessage `json:"bundle"`
			}
			if err := json.Unmarshal(raw, &in); err != nil {
				return nil, err
			}
			return svc.AssessBundle(in.Bundle)
		}),
	}
}

// Register validates the manifest and admits it to a fresh registry with a
// release envelope binding this exact manifest to this exact build.
func Register(svc *service.Service, root string) (*registry.Registry, error) {
	m, err := LoadManifest(root)
	if err != nil {
		return nil, err
	}
	if err := ValidateManifest(m); err != nil {
		return nil, err
	}
	digest, err := contract.ProfileDigest(m)
	if err != nil {
		return nil, err
	}
	impl := &registry.Implementation{Build: Build, ClassATools: Bindings(svc)}
	env := contract.ReleaseEnvelope{Manifest: digest, Implementation: Build}
	reg := registry.New()
	if err := reg.Register(m, impl, env); err != nil {
		return nil, err
	}
	return reg, nil
}
