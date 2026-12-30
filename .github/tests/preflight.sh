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

# "<commit> clean", or dirty, also when git cannot tell. A file that git is told
# to ignore changes in (skip-worktree, assume-unchanged) counts as dirty: its
# edits would not show. Files that .gitignore lists do not count.
state() {
    local head flags changes
    head="$(git rev-parse HEAD)" || return 1
    if flags="$(git ls-files -v)" && changes="$(git status --porcelain --untracked-files=normal)" \
        && [ -z "$changes" ] && ! grep -q '^[Shs] ' <<<"$flags"; then
        echo "$head clean"
    else
        echo "$head dirty"
    fi
}

# Write each step's script to $1/<number>.sh and its name to $1/<number>.name.
# Anything that this does not handle fails, so that no step is skipped or cut
# short: of the ready-made actions, only the two that prepare CI's machine pass.
steps() {
    awk -v out="$1" '
        function fail(what) { print "preflight: " FILENAME ":" FNR ": " what > "/dev/stderr"; failed = 1; exit 1 }
        /^  [a-z]/ { job = $1; block = with = 0; next }
        /^(env|defaults):/ { fail("cannot apply this setting here: " $0) }
        job != "check:" { next }
        block && (/^          / || /^ *$/) { print substr($0, 11) > file; next }
        with && /^          / { next }
        /^ *(#|$)/ { next }
        { block = with = 0 }
        /^      - name: / { name = substr($0, 15); next }
        /^      (- |  )uses: actions\/(checkout|setup-go)@/ { name = ""; next }
        /^        with:$/ { with = 1; next }
        /^        run: / {
            if (name == "") fail("a step to run needs a name")
            if ($2 ~ /^[>|]/ && $0 != "        run: |") fail("only | starts a script of several lines")
            file = sprintf("%s/%02d.sh", out, ++count)
            print name > (out "/" sprintf("%02d", count) ".name")
            if ($0 == "        run: |") { block = 1; printf "" > file }
            else print substr($0, 14) > file
            next
        }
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
    gitleaks git --redact --no-banner .
}

if [ "${1:-}" = steps ]; then
    run_steps
    exit
fi

if ! command -v gitleaks >/dev/null; then
    echo "preflight: install gitleaks first; the secret scan needs it" >&2
    exit 1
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
