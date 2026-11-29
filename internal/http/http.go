// Package http serves Tracker's shared JSON contract and the read-only
// dashboard. All /v1/ endpoints verify the local credential (header
// X-Tracker-Credential or ?credential=); static files and /healthz are
// served on the localhost-bound listener without auth.
package http

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
	"github.com/PithomLabs/tracker/internal/service"
)

// Server wires service methods to HTTP routes.
type Server struct {
	svc    *service.Service
	static fs.FS
	mux    *http.ServeMux
}

// New builds the route table over svc, serving static at /.
func New(svc *service.Service, static fs.FS) *Server {
	s := &Server{svc: svc, static: static, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	s.mux.HandleFunc("POST /v1/sessions", s.handleRegisterSession)
	s.mux.HandleFunc("POST /v1/context", s.handleContext)
	s.mux.HandleFunc("POST /v1/prompts", s.handlePrompt)
	s.mux.HandleFunc("POST /v1/reports", s.handleReport)
	s.mux.HandleFunc("POST /v1/scope", s.handleScope)
	s.mux.HandleFunc("POST /v1/completions", s.handleCompletion)
	s.mux.HandleFunc("GET /v1/assessment", s.handleAssessment)
	s.mux.HandleFunc("GET /v1/discover", s.handleDiscover)
	s.mux.HandleFunc("GET /v1/evidence", s.handleEvidence)
	s.mux.HandleFunc("GET /v1/baselines", s.handleBaselines)
	s.mux.HandleFunc("GET /v1/baseline", s.handleBaseline)
	s.mux.HandleFunc("GET /v1/activity", s.handleActivity)
	s.mux.HandleFunc("GET /v1/prompts", s.handlePrompts)
	s.mux.HandleFunc("GET /v1/prompt", s.handlePromptGet)
	s.mux.HandleFunc("GET /v1/queue", s.handleQueue)
	s.mux.HandleFunc("GET /v1/status", s.handleStatus)
	s.mux.HandleFunc("GET /v1/task", s.handleTask)
	s.mux.HandleFunc("GET /v1/timeline", s.handleTimeline)
	if static != nil {
		s.mux.Handle("/", http.FileServer(http.FS(static)))
	}
	return s
}

// Handler returns the mux with auth applied to /v1/.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			cred := r.Header.Get("X-Tracker-Credential")
			if cred == "" {
				cred = r.URL.Query().Get("credential")
			}
			if err := s.svc.CheckCredential(cred); err != nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credential"})
				return
			}
		}
		s.mux.ServeHTTP(w, r)
	})
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func (s *Server) handleRegisterSession(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Agent, Project, Task, Key string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	ses, err := s.svc.RegisterSession(in.Agent, in.Project, in.Task, in.Key)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ses)
}

func (s *Server) handleContext(w http.ResponseWriter, r *http.Request) {
	var in struct{ Project, Task string }
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	ctx, err := s.svc.GetContext(in.Project, in.Task)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ctx)
}

func (s *Server) handlePrompt(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Project, Task, Context string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	rec, err := s.svc.GetPrompt(in.Project, in.Task, in.Context)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Session string
		Kind    string
		Body    string
		Files   []string
		Test    *domain.TestEvidence
		Context string
		Project string
		Key     string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	rep, err := s.svc.PutReport(service.ReportInput{Project: in.Project, Session: in.Session, Kind: in.Kind, Body: in.Body, Files: in.Files, Test: in.Test, ContextID: in.Context, Key: in.Key})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// Protocol contract (POC, F-08): HTTP accepts note-only scope proposals.
// Structured `amendment` payloads are CLI-only by explicit decision; a
// submitted amendment field is ignored, never partially applied.
func (s *Server) handleScope(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Session string
		Body    string
		Context string
		Project string
		Key     string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	rep, err := s.svc.PutReport(service.ReportInput{Project: in.Project, Session: in.Session, Kind: domain.ReportScope, Body: in.Body, ContextID: in.Context, Key: in.Key})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleCompletion(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Session string
		Body    string
		Context string
		Project string
		Key     string
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	rep, err := s.svc.PutReport(service.ReportInput{Project: in.Project, Session: in.Session, Kind: domain.ReportCompletion, Body: in.Body, ContextID: in.Context, Key: in.Key})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleAssessment(w http.ResponseWriter, r *http.Request) {
	a, err := s.svc.GetAssessment(r.URL.Query().Get("project"), r.URL.Query().Get("task"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *Server) handleDiscover(w http.ResponseWriter, r *http.Request) {
	states, err := s.svc.Discover()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, states)
}

func (s *Server) handleEvidence(w http.ResponseWriter, r *http.Request) {
	items, err := s.svc.Evidence(r.URL.Query().Get("project"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleBaselines(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.ListBaselines(r.URL.Query().Get("project"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleBaseline(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.svc.GetBaseline(q.Get("project"), q.Get("version"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.Activity(r.URL.Query().Get("project"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePrompts(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.ListPrompts()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePromptGet(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.GetPromptByID(r.URL.Query().Get("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleQueue(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.Queue(r.URL.Query().Get("project"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	out, err := s.svc.Status(r.URL.Query().Get("project"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTask(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	out, err := s.svc.Task(q.Get("project"), q.Get("task"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleTimeline(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 0
	if s := q.Get("limit"); s != "" {
		fmt.Sscanf(s, "%d", &limit)
	}
	out, err := s.svc.Timeline(q.Get("project"), q.Get("kinds"), limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
