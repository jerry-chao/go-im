#!/usr/bin/env bash
set -euo pipefail

source_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
fixture=$(mktemp -d "${DELTA_SCRATCH_DIR:-${TMPDIR:-/tmp}}/im-flow-test.XXXXXX")
trap 'rm -rf -- "$fixture"' EXIT
mkdir -- "$fixture/scripts"
cp -- "$source_dir/im-flow" "$fixture/scripts/"
# Keep the fixture independent of the checkout and the user's Git identity.
git -C "$fixture" init -q
git -C "$fixture" -c user.name='Workflow Fixture' -c user.email='fixture@example.invalid' \
  -c commit.gpgsign=false -c core.editor=true commit -q --allow-empty -m 'Fixture base'
flow() { bash "$fixture/scripts/im-flow" "$@"; }
reject() {
  local message=$1
  shift
  if flow "$@" > "$fixture/output" 2>&1; then
    printf 'unexpected success: %s\n' "$*" >&2
    exit 1
  fi
  grep -F -- "$message" "$fixture/output"
}
expect_status() { local report; report=$(flow status "$1"); grep -Fxq "$2" <<< "$report"; }
stage() { expect_status "$1" "stage: $2"; }

printf 'Evidence from this fixture only.\n' > "$fixture/evidence.md"
printf 'Verdict: pass\nSynthetic evidence from this fixture only.\n' > "$fixture/pass.md"
printf 'Verdict: fail\nSynthetic failed observation.\n' > "$fixture/fail.md"
printf '  \n' > "$fixture/empty.md"
evidence="$fixture/evidence.md"
pass="$fixture/pass.md"
fail="$fixture/fail.md"

reject 'invalid run id' start ../escape feature
reject 'unknown workflow type' start unknown wrong
test ! -e "$fixture/.im-flow/runs/unknown"
flow start full feature
reject 'run already exists' start full change
expect_status full 'type: feature'
stage full requirements
reject 'current stage is requirements' advance full design "$evidence"
reject 'nonempty evidence' advance full requirements "$fixture/empty.md"
flow advance full requirements "$evidence"
flow block full "$evidence"
expect_status full 'status: blocked'
reject 'resume the blocked run' advance full design "$evidence"
flow resume full "$evidence"
stage full design
flow advance full design "$evidence"
reject 'gate requires Verdict: pass' advance full detailed-design "$evidence"
flow advance full detailed-design "$pass"
flow advance full implement "$evidence"
flow advance full verify "$pass"
reject 'gate requires Verdict: pass' advance full review "$fail"
flow advance full review "$pass"
reject 'current stage is deliver' advance full observe "$pass"
reject 'gate requires Verdict: pass' advance full deliver "$evidence"
flow advance full deliver "$pass"
reject 'gate requires Verdict: pass' advance full observe "$fail"
reject 'rework from observe' rework full optimize "$evidence"
reject 'rework from observe' rework full reproduce "$evidence"
flow rework full implement "$evidence"
stage full implement
flow advance full implement "$evidence"
for phase in verify review deliver observe; do flow advance full "$phase" "$pass"; done
reject 'gate requires Verdict: pass' advance full optimize "$evidence"
flow advance full optimize "$pass"
flow advance full close "$evidence"
stage full done
expect_status full 'status: complete'
reject 'a completed run is read-only' rework full implement "$evidence"
grep -Fxq 'status: blocked' "$fixture/.im-flow/runs/full/0002.md"
grep -Fxq 'action: rework' "$fixture/.im-flow/runs/full/0010.md"

flow start small change
expect_status small 'type: change'
flow advance small assess "$evidence"
flow advance small implement "$evidence"
flow advance small verify "$pass"
stage small deliver
flow advance small deliver "$pass"
flow advance small close "$evidence"
stage small done

flow start fix bugfix
expect_status fix 'type: bugfix'
reject 'current stage is reproduce' advance fix implement "$pass"
reject 'gate requires Verdict: pass' advance fix reproduce "$fail"
flow advance fix reproduce "$pass"
flow advance fix implement "$evidence"
reject 'gate requires Verdict: pass' advance fix verify "$fail"
flow advance fix verify "$pass"
flow advance fix deliver "$pass"
flow advance fix close "$evidence"
stage fix done

# A v1 run cannot be silently resumed or changed by the new runner.
old="$fixture/.im-flow/runs/old-version"
mkdir -- "$old"
printf 'workflow: 1\nstage: intake\nstatus: active\n' > "$old/0000.md"
reject 'workflow version mismatch' status old-version
reject 'workflow version mismatch' advance old-version intake "$pass"
test ! -e "$old/0001.md"
printf 'im-flow: three routes, evidence gates, rework and version pin passed\n'
