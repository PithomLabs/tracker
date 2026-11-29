package main

import (
	"flag"
	"fmt"
)

func runQueue(root string, args []string) error {
	fs := flag.NewFlagSet("queue", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("queue: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	q, err := svc.Queue(*project)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(q)
	}
	if q.Reason != "" {
		fmt.Printf("project %s: %s\n", q.Project, q.Reason)
		return nil
	}
	fmt.Printf("project %s baseline %s\n", q.Project, q.Baseline)
	for _, bucket := range []string{"ready", "in-progress", "waiting", "accepted"} {
		fmt.Printf("== %s ==\n", bucket)
		n := 0
		for _, e := range q.Entries {
			if e.Bucket != bucket {
				continue
			}
			n++
			fmt.Printf("  %-22s %s\n", e.ID, e.Title)
			for _, r := range e.Reasons {
				fmt.Printf("    - %s\n", r)
			}
		}
		if n == 0 {
			fmt.Println("  (none)")
		}
	}
	return nil
}
