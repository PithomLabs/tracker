package main

import (
	"flag"
	"fmt"
	"sort"

	"github.com/PithomLabs/tracker/internal/ownerauth"
)

func runMigrateLedger(root string, args []string) error {
	fs := flag.NewFlagSet("migrate-ledger", flag.ContinueOnError)
	apply := fs.Bool("apply", false, "write events (default is dry-run)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	var grant ownerauth.Grant
	if *apply {
		var err error
		grant, err = ownerCheckpoint(root, "migrate-ledger", "", "", "",
			"apply ledger migration (append genesis events)")
		if err != nil {
			return err
		}
	}
	rep, err := svc.MigrateLedger(!*apply, grant)
	if err != nil {
		return err
	}
	mode := "dry-run"
	if *apply {
		mode = "applied"
	}
	fmt.Printf("migration %s: %d events (%d skipped existing)\n", mode, rep.Events, rep.Skipped)
	for _, p := range rep.Projects {
		var kinds []string
		for k := range p.Counts {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		fmt.Printf("  %s:\n", p.Project)
		for _, k := range kinds {
			fmt.Printf("    %-28s %d\n", k, p.Counts[k])
		}
	}
	if !*apply {
		fmt.Println("re-run with --apply to write; originals are never modified")
	}
	return nil
}
