package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/PithomLabs/tracker/internal/reconcile"
	"github.com/PithomLabs/tracker/internal/sprite"
)

func runSpriteBuild(root string, args []string) error {
	fs := flag.NewFlagSet("sprite-build", flag.ContinueOnError)
	out := fs.String("out", "", "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("sprite-build: --out required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	_ = svc
	a, err := sprite.BuildArtifact(root, *out, sprite.TestBundle())
	if err != nil {
		return err
	}
	fmt.Printf("artifact %s: %d files bundle=%s\n", a.Dir, len(a.Files), a.Bundle)
	return nil
}

func runSpriteRun(_ string, args []string) error {
	fs := flag.NewFlagSet("sprite-run", flag.ContinueOnError)
	bundle := fs.String("bundle", "", "bundle directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *bundle == "" {
		return fmt.Errorf("sprite-run: --bundle required")
	}
	// No service, no store, no local reads beyond the bundle: this is the
	// exact handler path that executes on a Sprite.
	raw, err := os.ReadFile(filepath.Join(*bundle, "bundle.json"))
	if err != nil {
		return err
	}
	var b reconcile.Bundle
	if err := jsonUnmarshal(raw, &b); err != nil {
		return err
	}
	if err := reconcile.ValidateBundle(b); err != nil {
		return err
	}
	verdicts := reconcile.ReconcileBundle(b, time.Now().UTC())
	return printJSON(verdicts)
}

func runSpriteDemo(root string, args []string) error {
	fs := flag.NewFlagSet("sprite-demo", flag.ContinueOnError)
	backend := fs.String("backend", "local", "local|fly")
	dsAuth := fs.String("ds-auth", "", "D-S authorization reference (fly only)")
	name := fs.String("name", "", "sprite name (default tracker-poc-<date>)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	if *name == "" {
		*name = "tracker-poc-" + time.Now().UTC().Format("20060102-150405")
	}
	artifactDir, err := os.MkdirTemp("", "tracker-sprite-artifact-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(artifactDir)
	artifact, err := sprite.BuildArtifact(root, artifactDir, sprite.TestBundle())
	if err != nil {
		return err
	}
	var b sprite.Backend
	switch *backend {
	case "local":
		b = sprite.LocalBackend{}
	case "fly":
		fly, err := sprite.NewFlyBackend(os.Getenv("TRACKER_FLY_TOKEN"), *dsAuth)
		if err != nil {
			return err
		}
		b = fly
	default:
		return fmt.Errorf("sprite-demo: backend must be local or fly")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	tr := sprite.Run(ctx, b, *name, artifact, sprite.TestBundle())
	tr.DSAuth = *dsAuth
	recPath := "plans/records/sprite-" + *name + ".json"
	if svc.Store.Exists(recPath) {
		return fmt.Errorf("transcript %s exists; choose another --name", recPath)
	}
	if err := svc.Store.WriteJSON(recPath, tr); err != nil {
		return err
	}
	fmt.Printf("transcript %s backend=%s success=%v\n", recPath, tr.Backend, tr.Success)
	for _, s := range tr.Steps {
		fmt.Printf("  %-10s ok=%v %s\n", s.Name, s.OK, s.Detail)
	}
	if !tr.Success {
		os.Exit(1)
	}
	return nil
}
