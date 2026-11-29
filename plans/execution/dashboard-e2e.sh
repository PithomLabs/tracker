#!/bin/bash
# dashboard-e2e.sh — rebuild the prompt3.1 §7 nine-state lab from scratch.
#
# Run from the repository root:  ./plans/execution/dashboard-e2e.sh
# Builds ./tracker, creates a throwaway root under mktemp with a 2-repo
# "lab" project, and walks it through seven snapshots:
#   A  imported, baseline proposed      (§7 state 1)
#   B  approved, ready + waiting chain  (§7 states 2, 3, 9)
#   C  verified-unaccepted + reported-complete + failing tests (§7 states 4, 5, 8)
#   D  accepted, dependent unblocked    (§7 state 6)
#   E  open proposal + blocker          (§7 state 8)
#   F  proposal rejected + deferred     (§7 state 7)
#   G  amendment accepted, v3 proposed, stale reports (§7 states 7, 8)
# Prints each snapshot directory; serve one read-only and point the
# dashboard probe at it, e.g.:
#   tracker --root $SNAP serve --addr 127.0.0.1:8099 --credential "$(cat $SNAP/.tracker/credential)"
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO"
go build -o ./tracker ./cmd/tracker
TRK="$REPO/tracker"

LAB="$(mktemp -d)"
ROOT="$LAB/root"
mkdir -p "$ROOT/plans/projects" "$LAB/repos/clean" "$LAB/repos/dirty"
export GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@local GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@local

cat > "$LAB/repos/clean/plan.md" <<'EOF'
# Lab Plan

## Step1 Foundation

- Role: task
Lay the base.

- Acceptance: base exists.

## Step2 Widget

- Role: task
Build the widget.

- Requires Step1
- Acceptance: widget works.

## Step3 Gadget

- Role: task
Build the gadget.

- Acceptance: gadget works.

## Step4 Sparrow

- Role: task
Polish the sparrow.

- Requires Step2
- Acceptance: sparrow shines.
EOF
git -C "$LAB/repos/clean" init -q .
git -C "$LAB/repos/clean" add plan.md
git -C "$LAB/repos/clean" commit -qm plan
git -C "$LAB/repos/dirty" init -q .
git -C "$LAB/repos/dirty" commit -q --allow-empty -m init
echo changed > "$LAB/repos/dirty/newfile.txt"

cat > "$ROOT/plans/projects/lab.json" <<EOF
{"name":"lab","repos":[{"name":"clean","path":"$LAB/repos/clean","remote":""},{"name":"dirty","path":"$LAB/repos/dirty","remote":""}],"roadmap_sources":[{"path":"clean:plan.md","kind":"markdown"}]}
EOF

export TRACKER_CREDENTIAL="$("$TRK" --root "$ROOT" init 2>&1 | grep TRACKER_CREDENTIAL | cut -d= -f2)"
T() { "$TRK" --root "$ROOT" "$@"; }
# Owner ops on this throwaway root auto-answer the human checkpoint via
# pty-confirm.py (test-only; live roots always need a human at a terminal).
OWN() { python3 "$REPO/plans/execution/pty-confirm.py" "$TRK" --root "$ROOT" "$@"; }
snap() { rm -rf "$LAB/snap-$1"; cp -r "$ROOT" "$LAB/snap-$1"; echo "SNAP $1 $LAB/snap-$1"; }
jid() { python3 -c "import json,sys; print(json.load(sys.stdin)['id'])"; }
ctxof() { T get-context -project lab -task "$1" -format json | python3 -c "import json,sys; print(json.load(sys.stdin)['snapshot']['id'])"; }

# Stage A: imported, proposed.
T import-roadmap -project lab
snap A

# Stage B: approved; chain Step1 <- Step2 <- Step4 waits.
OWN approve-baseline -project lab -version v1
snap B

# Stage C: Step1 files + passing tests + completion => verified,
# unaccepted. Step3 completion-only + failing tests.
S1="$(T register-session -project lab -task TRK-LAB-0002 -agent e2e -key lab1 | jid)"
C1="$(ctxof TRK-LAB-0002)"
T put-files -project lab -session "$S1" -context "$C1" -files "clean:widget.go" > /dev/null
T put-tests -project lab -session "$S1" -context "$C1" -command "go test ./..." -exit 0 -output "ok" > /dev/null
T put-completion -project lab -session "$S1" -context "$C1" -body "Step1 done" > /dev/null
S3="$(T register-session -project lab -task TRK-LAB-0004 -agent e2e -key lab3 | jid)"
C3="$(ctxof TRK-LAB-0004)"
T put-completion -project lab -session "$S3" -context "$C3" -body "gadget done-ish" > /dev/null
T put-tests -project lab -session "$S3" -context "$C3" -command "go test ./..." -exit 1 -output "FAIL" > /dev/null
T assess -project lab > /dev/null
snap C

# Stage D: accept Step1; Step2 unblocks to ready.
OWN accept-item -project lab -task TRK-LAB-0002 -note "looks good"
snap D

# Stage E: blocker on Step2; open criteria proposal on Step3.
S2="$(T register-session -project lab -task TRK-LAB-0003 -agent e2e -key lab2 | jid)"
C2="$(ctxof TRK-LAB-0003)"
T put-blockers -project lab -session "$S2" -context "$C2" -body "waiting on vendor SDK" > /dev/null
P1="$(T propose-scope -project lab -session "$S3" -context "$C3" -body "add load criterion" \
  -amendment '{"kind":"criteria","task":"TRK-LAB-0004","criteria":["Acceptance: gadget works.","Acceptance: gadget loads fast."]}' | jid)"
T assess -project lab > /dev/null
snap E

# Stage F: reject P1; file + defer P2. Both clear deviation-review.
P2="$(T propose-scope -project lab -session "$S3" -context "$C3" -body "defer me" \
  -amendment '{"kind":"scope-note","task":"TRK-LAB-0004","scope":"note"}' | jid)"
OWN resolve-proposal -project lab -proposal "$P1" -decision reject -reason "not now" > /dev/null
OWN resolve-proposal -project lab -proposal "$P2" -decision defer -reason "later" > /dev/null
T assess -project lab > /dev/null
snap F

# Stage G: accept a criteria amendment; v3 proposed, Step3 reports stale.
P3="$(T propose-scope -project lab -session "$S3" -context "$C3" -body "add fast-load criterion" \
  -amendment '{"kind":"criteria","task":"TRK-LAB-0004","criteria":["Acceptance: gadget works.","Acceptance: gadget loads fast."]}' | jid)"
OWN resolve-proposal -project lab -proposal "$P3" -decision accept -reason "agreed" > /dev/null
T assess -project lab > /dev/null
snap G

echo "LAB $LAB"
echo "CRED $(cat "$ROOT/.tracker/credential")"
