#!/bin/bash
# poc-demo.sh — POC milestone demonstration: five proofs on a throwaway root.
#
# Run from the repository root:  ./plans/execution/poc-demo.sh
# Human checkpoints pause for the owner to type confirmations in their own
# terminal (the F-01 boundary working as designed). POC_DEMO_AUTO=1 answers
# them via pty-confirm.py for automated validation runs only.
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO"
go build -o ./tracker ./cmd/tracker
TRK="$REPO/tracker"

LAB="$(mktemp -d)"
ROOT="$LAB/root"
mkdir -p "$ROOT/plans/projects" "$LAB/repos/app"
export GIT_AUTHOR_NAME=demo GIT_AUTHOR_EMAIL=demo@local GIT_COMMITTER_NAME=demo GIT_COMMITTER_EMAIL=demo@local

beat() { echo; echo "=== BEAT: $1 ==="; }
T() { "$TRK" --root "$ROOT" "$@"; }
OWN() {
  if [ "${POC_DEMO_AUTO:-0}" = "1" ]; then
    python3 "$REPO/plans/execution/pty-confirm.py" "$TRK" --root "$ROOT" "$@"
  else
    echo "--> HUMAN CHECKPOINT (in THIS terminal, it is interactive):"
    echo "    $TRK --root $ROOT $*"
    "$TRK" --root "$ROOT" "$@"
  fi
}

# Fixture repo: real Go module with a real passing test (independent
# validation executes THIS, not agent claims).
cat > "$LAB/repos/app/go.mod" <<'EOF'
module demo

go 1.27
EOF
cat > "$LAB/repos/app/calc.go" <<'EOF'
package calc

func Add(a, b int) int { return a + b }
EOF
cat > "$LAB/repos/app/calc_test.go" <<'EOF'
package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Fatal("bad add")
	}
}
EOF
cat > "$LAB/repos/app/plan.md" <<'EOF'
# Demo Plan

## Phase1 Foundation

- Role: task
Lay the base.

- Acceptance: base exists.

## Phase2 Widget

- Role: task
Build the widget.

- Requires Phase1
- Acceptance: widget works.

## Phase3 Gadget

- Role: task
Build the gadget.

- Requires Phase2
- Acceptance: gadget works.
EOF
git -C "$LAB/repos/app" init -q .
git -C "$LAB/repos/app" add .
git -C "$LAB/repos/app" commit -qm demo
cat > "$ROOT/plans/projects/demo.json" <<EOF
{"name":"demo","repos":[{"name":"app","path":"$LAB/repos/app","remote":""}],
 "roadmap_sources":[{"path":"app:plan.md","kind":"markdown"}],
 "test_commands":[{"name":"test","argv":["go","test","./..."]}],
 "policy_version":"v1.0.0"}
EOF
mkdir -p "$ROOT/plans/policy"
echo "# Policy" > "$ROOT/plans/policy/v1.0.0.md"
export TRACKER_CREDENTIAL="$("$TRK" --root "$ROOT" init 2>&1 | grep TRACKER_CREDENTIAL | cut -d= -f2)"
T import-roadmap -project demo

beat "0. The old bypass is closed (agent credential cannot approve)"
OUT=$(echo | T approve-baseline -project demo -version v1 2>&1 || true)
case "$OUT" in
  *"interactive human checkpoint"*) echo "OK: non-interactive approve refused" ;;
  *) echo "FAIL: approve did not refuse: $OUT" >&2; exit 1 ;;
esac

beat "1. Agent retrieves approved context and eligible tasks"
OWN approve-baseline -project demo -version v1
S1=$(T register-session -project demo -task TRK-DEMO-0002 -agent alpha -key d1 | python3 -c "import json,sys;print(json.load(sys.stdin)['id'])")
CTX=$(T get-context -project demo -task TRK-DEMO-0002 -format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
echo "context: $CTX"
T queue -project demo

beat "2. Agents share persistent knowledge (findings)"
S2=$(T register-session -project demo -task TRK-DEMO-0002 -agent beta -key d2 | python3 -c "import json,sys;print(json.load(sys.stdin)['id'])")
C2=$(T get-context -project demo -task TRK-DEMO-0002 -format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
T put-findings -project demo -session "$S2" -context "$C2" -body "widget seam is calc.Add" > /dev/null
T get-assessment -project demo 2>/dev/null | head -3 || T assess -project demo | head -3

beat "3+4. Reported vs observed vs verified (claims do not verify)"
T put-files -project demo -session "$S1" -context "$CTX" -files "app:calc.go" > /dev/null
T put-tests -project demo -session "$S1" -context "$CTX" -command "go test ./..." -exit 0 -output "ok (agent claim)" > /dev/null
echo "--- assessment with claims only (no approved coverage yet):"
T assess -project demo
echo "--- stray uncommitted, unclaimed file appears as observed/unmapped:"
echo notes > "$LAB/repos/app/stray.txt"
T assess -project demo | grep -E "unmapped|TRK-DEMO-0002" || true

beat "Owner approves validation coverage explicitly (incl. project-wide *)"
PCOV=$(T propose-scope -project demo -session "$S1" -context "$CTX" -body "cover all with go test" \
  -amendment '{"kind":"coverage","command":"test","tasks":["*"]}' | python3 -c "import json,sys;print(json.load(sys.stdin)['id'])")
OWN resolve-proposal -project demo -proposal "$PCOV" -decision accept -reason "demo"
OWN approve-baseline -project demo -version v2
S1B=$(T register-session -project demo -task TRK-DEMO-0002 -agent alpha -key d1b | python3 -c "import json,sys;print(json.load(sys.stdin)['id'])")
CTXB=$(T get-context -project demo -task TRK-DEMO-0002 -format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
T put-files -project demo -session "$S1B" -context "$CTXB" -files "app:calc.go" > /dev/null
echo "--- assessment after independent go test run on current worktree:"
T assess -project demo | grep -E "TRK-DEMO-0002|verified|unmapped" || true

beat "5. Human acceptance unblocks dependents; blockers re-gate"
OWN accept-item -project demo -task TRK-DEMO-0002 -note "demo accept"
T queue -project demo
S3=$(T register-session -project demo -task TRK-DEMO-0003 -agent beta -key d3 | python3 -c "import json,sys;print(json.load(sys.stdin)['id'])")
C3=$(T get-context -project demo -task TRK-DEMO-0003 -format json | python3 -c "import json,sys;print(json.load(sys.stdin)['snapshot']['id'])")
T put-blockers -project demo -session "$S3" -context "$C3" -body "waiting on vendor SDK" > /dev/null
T assess -project demo > /dev/null
T queue -project demo

echo
echo "Dashboard (read-only, same state): serve and open the URL:"
echo "  $TRK --root $ROOT serve --addr 127.0.0.1:8099 --credential \"\$(cat $ROOT/.tracker/credential)\""
echo "  http://127.0.0.1:8099/   (lab root: $LAB)"
