package main

import (
	"flag"
	"fmt"
)

func runAssess(root string, args []string) error {
	fs := flag.NewFlagSet("assess", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("assess: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	a, err := svc.Assess(*project)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(a)
	}
	fmt.Printf("assessment %s baseline %s: %d items, %d unmapped, %d evidence\n",
		a.ID, a.Baseline, len(a.Items), len(a.Unmapped), len(a.Evidence))
	counts := map[string]int{}
	for _, it := range a.Items {
		counts[it.Status]++
	}
	for st, n := range counts {
		fmt.Printf("  %-24s %d\n", st, n)
	}
	return nil
}

func runAcceptItem(root string, args []string) error {
	fs := flag.NewFlagSet("accept-item", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	task := fs.String("task", "", "task item ID")
	note := fs.String("note", "", "acceptance note")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" || *task == "" {
		return fmt.Errorf("accept-item: --project and --task required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "accept-item", *project, *task, *note,
		fmt.Sprintf("accept task %s for project %s (note: %s)", *task, *project, *note))
	if err != nil {
		return err
	}
	if err := svc.AcceptItem(*project, *task, *note, grant); err != nil {
		return err
	}
	fmt.Printf("accepted %s %s\n", *project, *task)
	return nil
}
