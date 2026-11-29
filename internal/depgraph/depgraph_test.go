package depgraph

import (
	"strings"
	"testing"

	"github.com/PithomLabs/tracker/internal/domain"
)

func items(defs ...string) []domain.RoadmapItem {
	// Each def: "ID:dep1,dep2" or "ID" (no deps).
	var out []domain.RoadmapItem
	for _, d := range defs {
		id, deps, _ := strings.Cut(d, ":")
		var list []string
		if deps != "" {
			list = strings.Split(deps, ",")
		}
		out = append(out, domain.RoadmapItem{ID: id, DependsOn: list})
	}
	return out
}

func TestValidGraphs(t *testing.T) {
	if err := Validate("demo", items("TRK-DEMO-0001", "TRK-DEMO-0002:TRK-DEMO-0001")); err != nil {
		t.Fatalf("direct: %v", err)
	}
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0002", "TRK-DEMO-0002:TRK-DEMO-0003", "TRK-DEMO-0003")); err != nil {
		t.Fatalf("transitive chain: %v", err)
	}
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0002,TRK-DEMO-0003", "TRK-DEMO-0002", "TRK-DEMO-0003")); err != nil {
		t.Fatalf("diamond: %v", err)
	}
}

func TestSelfDuplicateUnknown(t *testing.T) {
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0001")); err == nil {
		t.Fatal("self-dependency must fail")
	}
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0002,TRK-DEMO-0002", "TRK-DEMO-0002")); err == nil {
		t.Fatal("duplicate must fail")
	}
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0099")); err == nil {
		t.Fatal("unknown ref must fail")
	}
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-OTHER-0002")); err == nil {
		t.Fatal("cross-project ref must fail")
	} else if !strings.Contains(err.Error(), "cross-project") {
		t.Fatalf("must name cross-project: %v", err)
	}
}

func TestCycles(t *testing.T) {
	if err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0002", "TRK-DEMO-0002:TRK-DEMO-0001")); err == nil {
		t.Fatal("2-cycle must fail")
	}
	err := Validate("demo", items("TRK-DEMO-0001:TRK-DEMO-0002", "TRK-DEMO-0002:TRK-DEMO-0003", "TRK-DEMO-0003:TRK-DEMO-0001"))
	if err == nil {
		t.Fatal("3-cycle must fail")
	}
	if !strings.Contains(err.Error(), "TRK-DEMO-0001") || !strings.Contains(err.Error(), "->") {
		t.Fatalf("cycle path missing: %v", err)
	}
}
