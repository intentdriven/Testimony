#!/usr/bin/env bash
# `make preflight`: run the steps of CI's "check" job, read from the workflow
# itself so that there is one list, and then the secret scan. zizmor runs only
# in CI.
#
# A pass writes .abcd/.work.local/preflight-receipts/<commit>, which `abcd land`
# asks for before it pushes. It is written only when the tree matched the commit
# at the start and at the end. It is a convenience: CI runs everything again.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

workflow=.github/workflows/ci.yml
receipts=.abcd/.work.local/preflight-receipts

# "<commit> clean", or dirty. A file that git is told to ignore changes in
# (skip-worktree, assume-unchanged) counts as dirty: its edits would not show.
state() {
    local changes=dirty flags
    flags="$(git ls-files -v)"
    if ! grep -q '^[Shs] ' <<<"$flags" && [ -z "$(git status --porcelain --untracked-files=normal)" ]; then
        changes=clean
    fi
    echo "$(git rev-parse HEAD) $changes"
}

# Write each step's script to $1/<number>.sh and its name to $1/<number>.name.
# A step with a key that this does not handle fails, so that none is run wrongly.
steps() {
    awk -v out="$1" '
        function fail(what) { print "preflight: " FILENAME ":" FNR ": " what > "/dev/stderr"; failed = 1; exit 1 }
        /^  [a-z]/ { job = $1; block = 0; next }
        job != "check:" { next }
        block && (/^          / || /^ *$/) { print substr($0, 11) > file; next }
        { block = 0 }
        /^      - name: / { name = substr($0, 15); next }
        /^      - uses: / { name = ""; next }
        /^        run: / {
            if (name == "") fail("a step to run needs a name")
            file = sprintf("%s/%02d.sh", out, ++count)
            print name > (out "/" sprintf("%02d", count) ".name")
            if ($0 == "        run: |") { block = 1; printf "" > file }
            else print substr($0, 14) > file
            next
        }
        /^        (uses|with):/ || /^          / || /^ *(#|$)/ { next }
        /^    (timeout-minutes|runs-on|steps):/ { next }
        { fail("cannot run this line here: " $0) }
        END { if (!failed && !count) { print "preflight: found no steps in " FILENAME > "/dev/stderr"; exit 1 } }
    ' "$workflow"
}

run_steps() {
    local script name
    for script in "$RUNNER_TEMP"/*.sh; do
        name="$(cat "${script%.sh}.name")"
        # With abcd here, race tests of two checkouts take turns.
        if [ -n "${PREFLIGHT_ABCD:-}" ] && grep -q -- '-race' "$script"; then
            abcd implement load --race-gate --preflight-state="$PREFLIGHT_BEGAN"
        fi
        echo "preflight: $name"
        bash -e "$script" || { echo "preflight: FAILED: $name" >&2; return 1; }
    done
    echo "preflight: Secret scan"
    if command -v gitleaks >/dev/null; then
        gitleaks git --redact --no-banner .
    else
        echo "preflight: skipped, gitleaks is not installed; CI runs it"
    fi
}

if [ "${1:-}" = steps ]; then
    run_steps
    exit
fi

PREFLIGHT_BEGAN="$(state)"
RUNNER_TEMP="$(mktemp -d)"
trap 'rm -rf "$RUNNER_TEMP"' EXIT
export PREFLIGHT_BEGAN RUNNER_TEMP
steps "$RUNNER_TEMP"

# With abcd here, wait until the computer has room for a full run.
if command -v abcd >/dev/null; then
    export PREFLIGHT_ABCD=1
    abcd implement load --wait --preflight-state="$PREFLIGHT_BEGAN" -- bash "$0" steps
else
    run_steps
fi

commit="${PREFLIGHT_BEGAN% *}"
if [ "$PREFLIGHT_BEGAN" != "$commit clean" ] || [ "$(state)" != "$PREFLIGHT_BEGAN" ]; then
    echo "preflight: passed, but no receipt: the files did not match the commit from start to end"
    exit
fi
mkdir -p "$receipts"
printf 'commit %s\nminted %s\nscope full\n' "$commit" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >"$receipts/$commit"
echo "preflight: passed, receipt written for ${commit:0:12}"
