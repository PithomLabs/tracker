package main

import (
	"flag"
	"fmt"
)

func runProbe(root string, args []string) error {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	folder := fs.String("folder", "", "folder to inspect")
	name := fs.String("name", "", "project name (default: folder basename)")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *folder == "" {
		return fmt.Errorf("probe: --folder required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	r, err := svc.ProbeFolder(*folder, *name)
	if err != nil {
		return err
	}
	rel, err := svc.WriteDraft(r)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(map[string]any{"result": r, "draft": rel})
	}
	fmt.Printf("probed %s -> project %s (git=%v branch=%s clean=%v)\n", r.Folder, r.Name, r.IsGit, r.Branch, r.Clean)
	for _, s := range r.Signals {
		fmt.Printf("  signal: %s\n", s)
	}
	for _, c := range r.Candidates {
		fmt.Printf("  doc %3d %s (%s)\n", c.Score, c.Path, joinReasons(c.Reasons))
	}
	for _, t := range r.Tests {
		fmt.Printf("  suggested test: %s: %v\n", t.Name, t.Argv)
	}
	fmt.Printf("draft written to %s -- review it, then: tracker adopt-draft --project %s\n", rel, r.Name)
	return nil
}

func runAdoptDraft(root string, args []string) error {
	fs := flag.NewFlagSet("adopt-draft", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("adopt-draft: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "adopt-draft", *project, "", "",
		fmt.Sprintf("adopt project draft %s as a live manifest", *project))
	if err != nil {
		return err
	}
	if err := svc.AdoptDraft(*project, grant); err != nil {
		return err
	}
	fmt.Printf("adopted %s\n", *project)
	return nil
}

func joinReasons(reasons []string) string {
	out := ""
	for i, r := range reasons {
		if i > 0 {
			out += ", "
		}
		out += r
	}
	return out
}
