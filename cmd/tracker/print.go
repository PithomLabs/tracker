package main

import (
	"encoding/json"
	"fmt"

	"github.com/PithomLabs/tracker/internal/domain"
)

func printStates(format string, states []domain.RepoState) error {
	if format == "json" {
		raw, err := json.MarshalIndent(states, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(raw))
		return nil
	}
	for _, s := range states {
		clean := "dirty"
		if s.Clean {
			clean = "clean"
		}
		fmt.Printf("%s/%s %s %s %s %s\n", s.Project, s.Repo, s.Branch, short(s.HEAD), clean, s.Path)
		if s.Note != "" {
			fmt.Printf("  note: %s\n", s.Note)
		}
	}
	return nil
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
