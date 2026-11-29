// Package depgraph validates task dependency graphs: references must be
// known and same-project, and the graph must be acyclic. Validation is a
// pure function over items; callers decide whether failure rejects (owner
// amendment path) or warns (harvest path, which preserves verbatim).
package depgraph

import (
	"fmt"
	"sort"
	"strings"

	"github.com/PithomLabs/tracker/internal/domain"
)

// Validate checks every item's DependsOn: known same-project references,
// no self-links, no duplicates, and no cycles (transitively). The first
// defect fails with the offending path.
func Validate(project string, items []domain.RoadmapItem) error {
	prefix := "TRK-" + strings.ToUpper(project)
	byID := map[string]*domain.RoadmapItem{}
	for i := range items {
		byID[items[i].ID] = &items[i]
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	sort.Strings(ids)
	for _, id := range ids {
		it := byID[id]
		seen := map[string]bool{}
		for _, dep := range it.DependsOn {
			if dep == id {
				return fmt.Errorf("depgraph: %s depends on itself", id)
			}
			if seen[dep] {
				return fmt.Errorf("depgraph: %s lists %s twice", id, dep)
			}
			seen[dep] = true
			if _, ok := byID[dep]; !ok {
				if looksCrossProject(dep, prefix) {
					return fmt.Errorf("depgraph: %s references cross-project task %s", id, dep)
				}
				return fmt.Errorf("depgraph: %s references unknown task %s", id, dep)
			}
		}
	}
	if cycle := findCycle(ids, byID); cycle != nil {
		return fmt.Errorf("depgraph: cycle: %s", strings.Join(cycle, " -> "))
	}
	return nil
}

// looksCrossProject reports whether dep is a well-formed foreign task ID.
func looksCrossProject(dep, prefix string) bool {
	if !strings.HasPrefix(dep, "TRK-") {
		return false
	}
	rest := strings.TrimPrefix(dep, "TRK-")
	i := strings.LastIndex(rest, "-")
	if i <= 0 {
		return false
	}
	for _, c := range rest[i+1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return "TRK-"+rest[:i] != prefix
}

// Transitive returns the full dependency closure of id in deterministic
// order (BFS over sorted edges), excluding id itself even on cycles.
func Transitive(items []domain.RoadmapItem, id string) []string {
	byID := map[string][]string{}
	for i := range items {
		byID[items[i].ID] = items[i].DependsOn
	}
	var out []string
	seen := map[string]bool{id: true}
	queue := append([]string(nil), byID[id]...)
	sort.Strings(queue)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		out = append(out, cur)
		next := append([]string(nil), byID[cur]...)
		sort.Strings(next)
		queue = append(queue, next...)
	}
	return out
}

// FindCycle returns one cycle path (closed loop, first ID repeated) or nil.
func FindCycle(items []domain.RoadmapItem) []string {
	byID := map[string]*domain.RoadmapItem{}
	for i := range items {
		byID[items[i].ID] = &items[i]
	}
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	sort.Strings(ids)
	return findCycle(ids, byID)
}

// findCycle returns one cycle path or nil (iterative DFS, deterministic).
func findCycle(ids []string, byID map[string]*domain.RoadmapItem) []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := map[string]int{}
	var stack []string
	var visit func(id string) []string
	visit = func(id string) []string {
		color[id] = gray
		stack = append(stack, id)
		deps := append([]string(nil), byID[id].DependsOn...)
		sort.Strings(deps)
		for _, dep := range deps {
			if _, ok := byID[dep]; !ok {
				continue
			}
			if color[dep] == gray {
				start := 0
				for stack[start] != dep {
					start++
				}
				return append(append([]string(nil), stack[start:]...), dep)
			}
			if color[dep] == white {
				if cycle := visit(dep); cycle != nil {
					return cycle
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[id] = black
		return nil
	}
	for _, id := range ids {
		if color[id] == white {
			if cycle := visit(id); cycle != nil {
				return cycle
			}
		}
	}
	return nil
}
