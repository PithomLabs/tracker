package service

import (
	"fmt"

	"github.com/PithomLabs/tracker/internal/depgraph"
	"github.com/PithomLabs/tracker/internal/domain"
)

// maxClosureDeps bounds transitive dependency traversal. Exceeding it
// is an explicit error, never a silent truncation: a partial closure
// would under-stale downstream contexts.
const maxClosureDeps = 1024

// depClosure returns the full transitive dependency closure of id over
// items in deterministic order, or an error when the closure is too
// large to reason about explicitly.
func depClosure(items []domain.RoadmapItem, id string) ([]string, error) {
	out := depgraph.Transitive(items, id)
	if len(out) > maxClosureDeps {
		return nil, fmt.Errorf("dependency closure of %s exceeds %d entries", id, maxClosureDeps)
	}
	return out, nil
}
