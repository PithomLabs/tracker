package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/PithomLabs/tracker/internal/ownerauth"
)

func runBackup(root string, args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	out := fs.String("out", "", "destination directory (default plans/records)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("backup: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	dest := *out
	if dest == "" {
		dest = filepath.Join(svc.Root(), "plans", "records")
	} else if abs, err := filepath.Abs(dest); err != nil {
		return err
	} else {
		dest = abs
	}
	arch, err := svc.BackupProject(*project, dest)
	if err != nil {
		return err
	}
	fmt.Println(arch)
	return nil
}

func runReset(root string, args []string) error {
	fs := flag.NewFlagSet("reset", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	backupDir := fs.String("backup-dir", "", "backup destination directory (default plans/records)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" {
		return fmt.Errorf("reset: --project required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "reset-project", *project, "", "",
		fmt.Sprintf("DELETE ALL state for project %s (a backup is written first)", *project))
	if err != nil {
		return err
	}
	if err := ownerauth.ConfirmText(os.Stderr,
		fmt.Sprintf("Type the project name to confirm deletion: %s", *project), *project); err != nil {
		return err
	}
	ack := false
	owned, err := svc.HasNativeOwnerEvents(*project)
	if err != nil {
		return err
	}
	if owned {
		fmt.Fprintln(os.Stderr, "WARNING: this project holds native owner history (approvals/acceptances/resolutions).")
		if err := ownerauth.ConfirmText(os.Stderr,
			"Type DELETE OWNER HISTORY to proceed (the backup preserves everything)", "DELETE OWNER HISTORY"); err != nil {
			return err
		}
		ack = true
	}
	dest := *backupDir
	if dest == "" {
		dest = filepath.Join(svc.Root(), "plans", "records")
	} else if abs, err := filepath.Abs(dest); err != nil {
		return err
	} else {
		dest = abs
	}
	rep, err := svc.ResetProject(*project, dest, ack, grant)
	if err != nil {
		return err
	}
	fmt.Printf("reset %s: backup %s, removed %d files\n", rep.Project, rep.Backup, len(rep.Removed))
	for _, left := range rep.Leftovers {
		fmt.Printf("leftover (kept): %s\n", left)
	}
	return nil
}

func runUpdateSources(root string, args []string) error {
	fs := flag.NewFlagSet("update-sources", flag.ContinueOnError)
	project := fs.String("project", "", "project name")
	sources := fs.String("sources", "", "comma-separated roadmap sources (repo:path or bare path for single-repo projects)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *project == "" || *sources == "" {
		return fmt.Errorf("update-sources: --project and --sources required")
	}
	var paths []string
	for _, p := range strings.Split(*sources, ",") {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			paths = append(paths, trimmed)
		}
	}
	if len(paths) == 0 {
		return fmt.Errorf("update-sources: at least one source required")
	}
	svc, err := authed(root)
	if err != nil {
		return err
	}
	grant, err := ownerCheckpoint(root, "update-sources", *project, "", strings.Join(paths, "\x00"),
		fmt.Sprintf("update roadmap sources for project %s to [%s]", *project, strings.Join(paths, ", ")))
	if err != nil {
		return err
	}
	if err := ownerauth.ConfirmText(os.Stderr,
		fmt.Sprintf("Type the project name to confirm source update: %s", *project), *project); err != nil {
		return err
	}
	rep, err := svc.UpdateSources(*project, paths, grant)
	if err != nil {
		return err
	}
	fmt.Printf("sources updated for %s (event %s, already_current=%v)\n", rep.Project, rep.EventID, rep.AlreadyCurrent)
	for _, d := range rep.New {
		fmt.Printf("  + %s %s\n", d.Path, d.SHA256)
	}
	return nil
}
