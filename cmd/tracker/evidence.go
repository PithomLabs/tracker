package main

import (
	"encoding/json"
	"flag"
	"fmt"
)

func runEvidence(root string, args []string) error {
	fs := flag.NewFlagSet("evidence", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("evidence: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	items, err := svc.Evidence(*project)
	if err != nil {
		return err
	}
	if *format == "json" {
		raw, err := json.MarshalIndent(items, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(raw))
		return nil
	}
	for _, it := range items {
		fmt.Printf("%-12s %-20s %s\n", it.Kind, it.Repo, it.Ref)
	}
	return nil
}
