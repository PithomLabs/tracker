package main

import (
	"encoding/json"
	"flag"
	"fmt"
)

func runHarvest(root string, args []string) error {
	fs := flag.NewFlagSet("harvest", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("harvest: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	base, err := svc.HarvestDraft(*project)
	if err != nil {
		return err
	}
	if *format == "json" {
		raw, err := json.MarshalIndent(base, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(raw))
		return nil
	}
	fmt.Printf("project %s: %d sources, %d items (unsaved draft)\n", base.Project, len(base.Sources), len(base.Items))
	for _, s := range base.Sources {
		fmt.Printf("  src %s %s\n", s.Path, s.SHA256[:19])
	}
	for _, w := range base.Warnings {
		fmt.Printf("  warning: %s\n", w)
	}
	return nil
}

func runImportRoadmap(root string, args []string) error {
	fs := flag.NewFlagSet("import-roadmap", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("import-roadmap: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	version, err := svc.ImportRoadmap(*project)
	if err != nil {
		return err
	}
	base, err := svc.GetBaseline(*project, version)
	if err != nil {
		return err
	}
	fmt.Printf("imported %s %s (%s): %d items from %d sources\n",
		base.Project, base.Version, base.Status, len(base.Items), len(base.Sources))
	for _, w := range base.Warnings {
		fmt.Printf("  warning: %s\n", w)
	}
	return nil
}

func runApproveBaseline(root string, args []string) error {
	fs := flag.NewFlagSet("approve-baseline", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	version := fs.String("version", "", "baseline version")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" || *version == "" {
		return fmt.Errorf("approve-baseline: --project and --version required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "approve-baseline", *project, *version, "",
		fmt.Sprintf("approve baseline %s for project %s", *version, *project))
	if err != nil {
		return err
	}
	if err := svc.ApproveBaseline(*project, *version, grant); err != nil {
		return err
	}
	fmt.Printf("approved %s %s\n", *project, *version)
	return nil
}

func runRejectBaseline(root string, args []string) error {
	fs := flag.NewFlagSet("reject-baseline", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	version := fs.String("version", "", "baseline version")
	reason := fs.String("reason", "", "reason")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" || *version == "" {
		return fmt.Errorf("reject-baseline: --project and --version required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "reject-baseline", *project, *version, *reason,
		fmt.Sprintf("reject baseline %s for project %s (reason: %s)", *version, *project, *reason))
	if err != nil {
		return err
	}
	if err := svc.RejectBaseline(*project, *version, *reason, grant); err != nil {
		return err
	}
	fmt.Printf("rejected %s %s\n", *project, *version)
	return nil
}
