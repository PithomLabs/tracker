package main

import (
	"flag"
	"fmt"
	"os"
)

func runRelease(root string, args []string) error {
	fs := flag.NewFlagSet("release", flag.ContinueOnError)
	binary := fs.String("binary", "", "built tracker binary to bind")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *binary == "" {
		return fmt.Errorf("release: --binary required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	b, err := svc.WriteRelease(*binary)
	if err != nil {
		return err
	}
	fmt.Printf("wrote tracker-release.json miniapp=%s build=%s\n", b.Miniapp, b.Envelope.Build)
	fmt.Printf("  manifest %s\n  binary   %s\n  web-dist %s\n", b.Envelope.Manifest, b.Envelope.Artifact, b.WebDist)
	return nil
}

func runVerifyRelease(root string, args []string) error {
	fs := flag.NewFlagSet("verify-release", flag.ContinueOnError)
	binary := fs.String("binary", "", "built tracker binary to verify")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *binary == "" {
		return fmt.Errorf("verify-release: --binary required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	results, err := svc.VerifyRelease(*binary)
	if err != nil {
		return err
	}
	failed := false
	for _, r := range results {
		status := "OK"
		if !r.OK {
			status = "MISMATCH"
			failed = true
		}
		fmt.Printf("%-10s %s\n  expected %s\n  actual   %s\n", r.Artifact, status, r.Expected, r.Actual)
	}
	if failed {
		os.Exit(1)
	}
	return nil
}
