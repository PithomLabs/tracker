package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/PithomLabs/tracker/internal/ledger"
)

func openLedger(root, project string) (*ledger.Ledger, error) {
	if _, err := authed(root); err != nil {
		return nil, err
	}
	return ledger.Open(root+"/plans/ledger", project)
}

func runLedgerVerify(root string, args []string) error {
	fs := flag.NewFlagSet("ledger-verify", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	l, err := openLedger(root, *project)
	if err != nil {
		return err
	}
	if err := l.Verify(); err != nil {
		return err
	}
	events, _ := l.Read()
	fmt.Printf("ledger %s: %d events verified OK\n", *project, len(events))
	return nil
}

func runLedgerHead(root string, args []string) error {
	fs := flag.NewFlagSet("ledger-head", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	format := fs.String("format", "text", "text|json")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	seq, gov, err := svc.LedgerHead(*project)
	if err != nil {
		return err
	}
	if *format == "json" {
		return printJSON(map[string]int{"sequence": seq, "governance_revision": gov})
	}
	fmt.Printf("%s head: sequence=%d governance_revision=%d\n", *project, seq, gov)
	return nil
}

func runLedgerLog(root string, args []string) error {
	fs := flag.NewFlagSet("ledger-log", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	n := fs.Int("n", 20, "tail lines")
	if err := fs.Parse(args); err != nil {
		return err
	}
	l, err := openLedger(root, *project)
	if err != nil {
		return err
	}
	events, err := l.Read()
	if err != nil {
		return err
	}
	if len(events) > *n {
		events = events[len(events)-*n:]
	}
	for i := range events {
		e := &events[i]
		ts := e.RecordedAt
		if t, err := time.Parse(time.RFC3339Nano, ts); err == nil {
			ts = t.Format("01-02 15:04:05")
		}
		fmt.Printf("%5d r%-4d %-26s %-7s %-22s %s\n", e.Sequence, e.GovernanceRev, e.EventType, e.Actor, e.TaskID, ts)
	}
	return nil
}

func runRebuild(root string, args []string) error {
	fs := flag.NewFlagSet("rebuild", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	if err := svc.Rebuild(*project); err != nil {
		return err
	}
	fmt.Printf("rebuilt projections for %s\n", *project)
	return nil
}
