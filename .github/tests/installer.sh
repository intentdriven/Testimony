#!/bin/sh
# Run from the repository root. Use a synthetic release in CI, or pass the
# release asset directory to exercise the native archive before publication.
set -eu
installer="$PWD/install.sh"
version=$(sed -n 's/^VERSION="\(.*\)"$/\1/p' "$installer")
test -n "$version"
# macOS ends TMPDIR with a slash.
tmp=${TMPDIR:-/tmp}
work=$(mktemp -d "${tmp%/}/testimony-installer-test.XXXXXX")
trap 'rm -rf "$work"' EXIT
export PATH="$work/bin:$PATH" HOME="$work" TMPDIR="$work"
mkdir "$work/bin" "$work/assets"
os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) echo "unsupported test platform" >&2; exit 1 ;;
esac
asset="testimony_${version}_${os}_${arch}.tar.gz"
native=0
if [ "$#" -eq 1 ]; then
    native=1
    cp "$1/$asset" "$1/SHA256SUMS" "$work/assets/"
else
    (
        cd "$work/assets"
        cat > testimony <<EOF
#!/bin/sh
case "\$1" in
    version)
        if test -n "\${LAUNCH_ERROR:-}"; then
            echo 'dyld: missing LC_UUID load command' >&2
            exit 1
        fi
        echo "testimony \${STAGED_VERSION:-$version}" ;;
    --help)
        case "\${HELP_FORMAT:-}" in
            v0.4.0|legacy|sample-only)
                echo "  testimony demo  [-out DIR]"
                test "\$HELP_FORMAT" = v0.4.0 || echo "  testimony sample  [-out DIR]"
                if test "\$HELP_FORMAT" = legacy; then
                    echo "  testimony ui  [-out DIR] [-no-open]"
                    echo "                open your local session library in a browser"
                fi ;;
            *)
                echo "  sample         Create an offline sample"
                echo "  open           Open the local library"
                echo "  record clicks  Capture clicks only" ;;
        esac ;;
    sample) echo "Created a sample session" ;;
    *) echo "testimony $version" ;;
esac
EOF
        tar -czf "$asset" testimony
        if command -v shasum >/dev/null; then shasum -a 256 "$asset"
        else sha256sum "$asset"
        fi > SHA256SUMS
    )
fi

# Stub the network and dependency checks. The installer itself checks the
# manifest, unpacks the archive, probes the version, and stages the binary.
cat > "$work/bin/curl" <<'EOF'
#!/bin/sh
touch "$TMPDIR/${FETCH_MARKER:-fetched}"
cp "$TMPDIR/assets/${4##*/}" "$3"
EOF
cat > "$work/bin/gh" <<'EOF'
#!/bin/sh
case "$1 $2" in
    "auth status") exit 0 ;;
    "attestation verify")
        if [ "$3" = --help ]; then
            echo 'gh attestation verify'
            [ "${LEGACY_GH:-0}" = 1 ] || echo '  --signer-workflow string'
            exit 0
        fi
        if [ "${MISLEADING_ERROR:-0}" = 1 ]; then
            echo 'verification unavailable: unknown flag in server reply' >&2
            exit 1
        fi
        exit "${VERIFY_STATUS:-0}" ;;
    *) exit 1 ;;
esac
EOF
touch "$work/bin/ffmpeg" "$work/bin/whisperx"
chmod +x "$work/bin/"*
cd "$work"
failed=0
fail() { echo "FAIL: $*" >&2; failed=1; }
refuse() {
    expected=$1; shift
    if sh "$installer" "$@" >log 2>&1; then fail "accepted $*"
    elif ! grep -Fq -- "$expected" log; then fail "expected '$expected' for $*"
    fi
}
for flag in --dir -d --version; do
    refuse "needs a value" "$flag" --no-deps
done
(unset HOME TESTIMONY_INSTALL_DIR; sh "$installer" --help) >log 2>&1 \
    || fail "help requires HOME"
(unset HOME TESTIMONY_INSTALL_DIR; sh "$installer" --no-deps) >log 2>&1 \
    && fail "missing default directory accepted"
grep -q -- '--dir' log || fail "missing HOME error offers no --dir"
test ! -f fetched || fail "fetched before rejecting missing argument"
for version_arg in 'v1/extra' 'v1?download' 'v1#part' 'v1 2' '..' 'v1
next-line'; do
    FETCH_MARKER=bad-tag refuse "invalid release tag" --version "$version_arg" --no-deps
done
test ! -e bad-tag || fail "requested a download for an invalid release tag"
if grep -q 'next-line' log; then fail "echoed an invalid release tag"; fi
mkdir -p occupied/testimony
refuse "is a directory" --no-deps --dir occupied
test -z "$(ls -A occupied/testimony)" || fail "left a staged file in the directory"
touch occupied-file
refuse "choose another --dir" --no-deps --dir occupied-file
test ! -f fetched || fail "fetched before checking the destination"
refuse "choose another --dir" --no-deps --dir occupied-file/nested/bin
test ! -f fetched || fail "fetched before checking the destination's parent"
mkdir readonly-parent
chmod 555 readonly-parent
# Privileged users can still write to a mode 555 directory.
if [ ! -w readonly-parent ]; then
    refuse "choose another --dir" --no-deps --dir readonly-parent/new/bin
    test ! -f fetched || fail "fetched before checking destination permissions"
fi
chmod 755 readonly-parent

# Execute the printed export from a different directory in a fresh shell.
check_path_tip() {
    sed -n 's/^  export PATH=/export PATH=/p' log > tip
    cat >> tip <<'EOF'
test "$(command -v testimony)" = "$1" || exit 1
shift
for helper do
    test "$(command -v "${helper##*/}")" = "$helper" || exit 1
done
EOF
    tip_target="$work/$1/testimony"
    tip_case=$2
    shift 2
    (cd assets && sh ../tip "$tip_target" "$@") 2>/dev/null || fail "PATH tip: $tip_case"
}
check_next_step() {
    sed -n '/^  .* --help$/p' log > next
    test -s next || { fail "no --help command after install"; return; }
    (cd assets && sh ../next) > output || fail "help command failed"
    test -s output || fail "help command selected an older binary"
}
# Let a shell parse the quoted executable and arguments without starting
# either the microphone or the demo server.
check_capture_tip() {
    sed -n "/^  .* $2\$/s/^  /set -- /p" log > capture-tip
    test -s capture-tip || { fail "no $2 command"; return; }
    cat >> capture-tip <<'EOF'
test "$1" = "$expected" || exit 1
shift
test "$*" = "$action"
EOF
    (cd assets && expected="$work/$1/testimony" action="$2" sh ../capture-tip) || fail "incorrect $2 command"
}
check_sample_tip() {
    sed -n '/^  .* sample$/p' log > next
    test -s next || { fail "no offline sample command for a build with sample support"; return; }
    (cd assets && sh ../next) > output || fail "sample command failed"
    grep -q 'Created a sample session' output || fail "sample command selected another binary"
    if [ "$native" = 1 ]; then
        sed -n '/ draft tests -render -session /p' output > render
        test -s render || fail "missing sample follow-up command"
        (cd assets && sh ../render) > plan || fail "sample follow-up requires a PATH change"
        grep -q 'T-001' plan || fail "sample follow-up selected another binary"
    fi
}
dest="install dir"
SHELL=/bin/sh sh "$installer" --dir "$dest" >log
check_path_tip "$dest" "relative --dir with spaces"
test "$("$dest/testimony" version)" = "testimony $version" || fail "wrong installed version"
grep -q 'Provenance verified' log || fail "missing provenance check"
check_capture_tip "$dest" "record -demo"
grep -q 'clicks only' log || fail "unclear demo instructions"
check_capture_tip "$dest" "record clicks"
check_capture_tip "$dest" open
if grep -Eq ' (demo|ui)$' log; then fail "suggested a legacy command for compact help"; fi
test ! -e "$HOME/Testimony" || fail "installer ran the sample itself"
check_sample_tip

SHELL=/bin/bash TESTIMONY_INSTALL_DIR="Alice's tools" sh "$installer" --no-deps >log
check_path_tip "Alice's tools" "apostrophe in TESTIMONY_INSTALL_DIR"
grep -Fq '/.bashrc' log || fail "missing bash startup file"
grep -q 'macOS' log || fail "binary-only guidance omits capture platform"
check_next_step
check_capture_tip "Alice's tools" open
check_sample_tip

touch bin/testimony
chmod +x bin/testimony
SHELL=/bin/zsh PATH="$PATH:$work/$dest" sh "$installer" --dir "$dest" --no-deps >log
check_path_tip "$dest" "another testimony earlier on PATH"
grep -Fq '/.zshrc' log || fail "missing zsh startup file"
check_next_step
check_sample_tip
test "$("$dest/testimony" version)" = "testimony $version" || fail "wrong version after upgrade"
PATH="$dest:$PATH" sh "$installer" --dir "$dest" --no-deps >log
check_path_tip "$dest" "relative PATH breaks after cd"
sh "$installer" --dir "tools:local" --no-deps >log
if grep -q 'export PATH=' log; then fail "invalid PATH tip for a directory containing a colon"; fi
check_next_step
sh "$installer" --dir "tools:local" >log
check_next_step
(unset HOME TESTIMONY_INSTALL_DIR; PATH="$work/$dest:$PATH" sh "$installer" --dir "$dest" --no-deps) >log 2>&1 \
    || fail "explicit --dir requires HOME"
if grep -q 'export PATH=' log; then fail "unnecessary PATH tip"; fi
grep -q '^  testimony --help$' log || fail "missing short next step when on PATH"
grep -q 'testimony sample -out ./sessions$' log || fail "sample tip needs an explicit root without HOME"
grep -q 'testimony open -out ./sessions$' log || fail "open tip needs an explicit root without HOME"
(unset HOME TESTIMONY_INSTALL_DIR; PATH="$work/$dest:$PATH" sh "$installer" --dir "$dest") >log 2>&1 \
    || fail "capture tips require HOME"
grep -q 'testimony record clicks -out ./sessions$' log || fail "clicks tip needs an explicit root without HOME"
grep -q 'testimony record -demo -out ./sessions$' log || fail "voice tip needs an explicit root without HOME"
if [ "$#" -eq 0 ]; then
    HELP_FORMAT=v0.4.0 sh "$installer" --dir "$dest" >log
    check_capture_tip "$dest" demo
    if grep -Eq ' (sample|ui|open|record clicks)$' log; then fail "suggested an unavailable command for v0.4.0"; fi
    HELP_FORMAT=legacy sh "$installer" --dir "$dest" >log
    check_capture_tip "$dest" demo
    check_capture_tip "$dest" ui
    if grep -q ' open$' log; then fail "mistook the ui description for an open command"; fi
    check_sample_tip
    HELP_FORMAT=sample-only sh "$installer" --dir "$dest" --no-deps >log
    if grep -Eq ' (ui|open)$' log; then fail "suggested a browser for a sample-only release"; fi
    check_sample_tip
    # A release linked with an older Go toolchain may not start on macOS.
    # Keep the working binary and give a runnable source-build alternative.
    echo existing > "Alice's tools/testimony"
    export LAUNCH_ERROR=1
    refuse "failed to run" --dir "Alice's tools" --no-deps
    unset LAUNCH_ERROR
    grep -qx existing "Alice's tools/testimony" || fail "launch failure replaced installed binary"
    grep -q 'Go 1.24' log || fail "missing macOS compiler guidance"
    cat > bin/go <<'EOF'
#!/bin/sh
test "$*" = "install ./cmd/testimony" && test "$GOBIN" = "$expected_dir"
EOF
    chmod +x bin/go
    check_source_tip() {
        sed -n '/^  .*GOBIN=.* go install .\/cmd\/testimony$/p' log > fallback
        test -s fallback && (cd assets && expected_dir="$1" "$2" ../fallback) \
            || fail "$3 ignores chosen source install directory"
    }
    check_source_tip "$work/Alice's tools" sh "launch failure"

    export STAGED_VERSION=dev
    refuse "release binary reports" --dir "Alice's tools" --no-deps
    unset STAGED_VERSION
    grep -qx existing "Alice's tools/testimony" || fail "version mismatch replaced installed binary"
    test "$(ls -A "Alice's tools")" = testimony || fail "version mismatch left a staged file"
    check_source_tip "$work/Alice's tools" sh "version mismatch"

    # The offline fetch stub has no archive for this version.
    refuse "could not download testimony_" --version v-missing --dir "Alice's tools" --no-deps
    check_source_tip "$work/Alice's tools" sh "archive download failure"
    grep -qx existing "Alice's tools/testimony" || fail "download failure replaced installed binary"

    # Every printed command must survive copying one line into a fresh shell.
    # Include a literal backslash-n as well as real trailing newlines.
    newline='
'
    for shell in sh bash dash; do
        for form in relative absolute; do
            target="Alice's \\n tools$newline"
            if [ "$form" = absolute ]; then target="$work/$target$newline"; fi
            case "$target" in /*) expected_dir=$target ;; *) expected_dir="$work/$target" ;; esac
            "$shell" "$installer" --dir "$target" --no-deps >log
            sed -n '/^  .*export PATH=/p' log > tip
            echo 'test "$(command -v testimony)" = "$1/testimony"' >> tip
            (cd assets && "$shell" ../tip "$expected_dir") || fail "$shell $form trailing newline in PATH"
            sed -n '/^  .* --help$/p' log > next
            test -s next && (cd assets && "$shell" ../next) > output && test -s output \
                || fail "$shell $form trailing newline in executable"
            if VERIFY_STATUS=1 "$shell" "$installer" --dir "$target" --no-deps >log 2>&1; then
                fail "$shell accepted a failed release check"
            fi
            grep -q 'attestation verification FAILED' log || fail "$shell missed the verification failure"
            check_source_tip "$expected_dir" "$shell" "$shell $form verification failure"
        done
    done
fi

# A detached process can pass -r and -w on /dev/tty but fail to open it.
# A directory reproduces those semantics even when the test has a terminal.
# Limit PATH so installed optional dependencies cannot hide the prompts.
mkdir closed-tty detached-bin
for tool in curl gh cp touch chmod uname tr mktemp rm awk grep sed mkdir tar gzip mv shasum sha256sum perl; do
    if path=$(command -v "$tool"); then ln -s "$path" "detached-bin/$tool"; fi
done
if FETCH_MARKER=premature PATH="$work/detached-bin" /bin/sh "$installer" --no-deps >log 2>&1; then
    fail "accepted missing install utility"
fi
test ! -e premature || fail "downloaded before detecting missing install utility"
grep -Fq 'go install ./cmd/testimony' log || fail "missing build guidance for minimal environment"
ln -s "$(command -v install)" detached-bin/install

# A verifier can print a matching digest or a misleading diagnostic and
# still fail. Neither is a successful verification.
mkdir failed-digest
cat > failed-digest/shasum <<'EOF'
#!/bin/sh
awk -v name="$TEST_ASSET" '$2 == name {print $1, "-"}' "$TMPDIR/assets/SHA256SUMS"
exit 1
EOF
chmod +x failed-digest/shasum
if TEST_ASSET="$asset" PATH="$work/failed-digest:$work/detached-bin" /bin/sh "$installer" --dir rejected-digest --no-deps >log 2>&1; then
    fail "accepted failed checksum command"
fi
test ! -e rejected-digest/testimony || fail "installed despite failed checksum command"
if MISLEADING_ERROR=1 /bin/sh "$installer" --dir rejected-attestation --no-deps >log 2>&1; then
    fail "accepted failed provenance check containing an unrelated flag error"
fi
test ! -e rejected-attestation/testimony || fail "installed despite failed provenance verification"
LEGACY_GH=1 VERIFY_STATUS=1 /bin/sh "$installer" --dir legacy-provenance --no-deps >log 2>&1 \
    || fail "rejected a legacy verifier without signer support"
grep -q 'checksum alone' log || fail "missing legacy verifier notice"
mkdir probe-error
cat > probe-error/grep <<'EOF'
#!/bin/sh
case "$*" in *--signer-workflow*) exit 2 ;; esac
exec "$REAL_GREP" "$@"
EOF
chmod +x probe-error/grep
if REAL_GREP="$(command -v grep)" PATH="$work/probe-error:$work/detached-bin" VERIFY_STATUS=1 \
    /bin/sh "$installer" --dir failed-probe --no-deps >log 2>&1; then
    fail "a verifier capability probe error was classified as missing support"
fi
grep -q 'attestation verification FAILED' log || fail "inconclusive probe skipped verification"

mkdir no-checksum
for utility in detached-bin/*; do
    case "$utility" in */shasum|*/sha256sum) continue ;; esac
    ln -s "$work/$utility" no-checksum/
done
if FETCH_MARKER=unchecked PATH="$work/no-checksum" /bin/sh "$installer" --no-deps >log 2>&1; then
    fail "accepted missing checksum utility"
fi
grep -q 'shasum or sha256sum' log || fail "missing checksum utility guidance"
test ! -e unchecked || fail "downloaded before detecting missing checksum utility"

for utility in awk mkdir mv rm grep sed mktemp tr uname; do
    mv "detached-bin/$utility" "$utility"
    if FETCH_MARKER="fetched-$utility" PATH="$work/detached-bin" /bin/sh "$installer" --no-deps --dir 'two
lines' >log 2>&1; then
        fail "accepted missing $utility"
    fi
    mv "$utility" detached-bin/
    grep -Fq "need the '$utility' utility" log || fail "missing $utility guidance"
    test ! -e "fetched-$utility" || fail "downloaded before detecting missing $utility"
done

mv detached-bin/curl curl
if PATH="$work/detached-bin" /bin/sh "$installer" --no-deps >log 2>&1; then
    fail "accepted missing download tool"
fi
mv curl detached-bin/
grep -Fq 'go install ./cmd/testimony' log || fail "missing source fallback without a downloader"
if grep -q '^Downloading' log; then fail "announced a download without a downloader"; fi

if FETCH_MARKER=no-scratch TMPDIR="$work/not-a-directory" PATH="$work/detached-bin" \
    /bin/sh "$installer" --no-deps >log 2>&1; then
    fail "installed without temporary storage"
fi
grep -q 'TMPDIR' log || fail "no temporary storage guidance"
if grep -q '^Downloading' log; then fail "announced a download without temporary storage"; fi

# Cleanup is limited to scratch paths created by this invocation. Use a
# recording double so that this check never removes the supplied markers.
mkdir report-cleanup
cat > report-cleanup/rm <<'EOF'
#!/bin/sh
printf '%s\n' "$@" >> "$TMPDIR/cleanup-arguments"
EOF
chmod +x report-cleanup/rm
if PATH="$work/report-cleanup:$work/detached-bin" VERIFY_STATUS=1 \
    tmp2=parent-media gnupg=parent-keyring uvd=parent-tools staged=parent-stage stage_dir=parent-directory \
    /bin/sh "$installer" --no-deps --dir cleanup-check >log 2>&1; then
    fail "accepted a failed release check during cleanup"
fi
grep -q 'attestation verification FAILED' log || fail "missing verification error during cleanup"
grep -q 'testimony-install\.' cleanup-arguments || fail "missing cleanup of installer temporary directory"
if grep -q '^parent-' cleanup-arguments; then fail "included caller variables in cleanup"; fi

# A verified executable is staged in a private directory beside the
# destination. A failure to reserve that directory keeps the old command.
mkdir no-stage stage-check
printf '%s\n' existing > stage-check/testimony
cat > no-stage/mktemp <<'EOF'
#!/bin/sh
case "$2" in
    "$TMPDIR"/stage-check/*) exit 1 ;;
    *) exec "$TMPDIR/detached-bin/mktemp" "$@" ;;
esac
EOF
chmod +x no-stage/mktemp
if PATH="$work/no-stage:$work/detached-bin" /bin/sh "$installer" --no-deps --dir stage-check >log 2>&1; then
    fail "installed without reserving a private staging directory"
fi
grep -qx existing stage-check/testimony || fail "replaced existing binary without staging space"

# Interrupt only this test shell while staging. Both temporary directories
# must disappear and the original executable must remain.
sed '/^main "\$@"/d' "$installer" > interrupt.sh
cat >> interrupt.sh <<'EOF'
install() {
    test -d "$tmp" && test -d "$stage_dir" || exit 1
    printf '%s\n' "$tmp" "$stage_dir" > reserved
    kill -TERM "$$"
    exit 1
}
main "$@"
EOF
for shell in sh bash dash; do
    shell_cmd=$(command -v "$shell") || continue
    rc=0
    : > reserved
    PATH="$work/detached-bin" "$shell_cmd" interrupt.sh --no-deps --dir stage-check >log 2>&1 || rc=$?
    test "$rc" = 130 || fail "$shell failed to stop on interrupt"
    test -s reserved || fail "$shell interrupted before staging"
    while IFS= read -r reserved; do
        test ! -e "$reserved" || fail "$shell left temporary files after interrupt"
    done < reserved
    grep -qx existing stage-check/testimony || fail "$shell replaced existing command on interrupt"
done

# Exercise the optional tool choice independently of the archive platform.
# A native Apple Silicon machine may not run Intel-only executables.
cat > detached-bin/arch <<'EOF'
#!/bin/sh
test "$*" = "-x86_64 /usr/bin/true" && test "${RUNS_INTEL:-yes}" = yes
EOF
chmod +x detached-bin/arch
sed '/^main "\$@"/d' "$installer" > choose-ffmpeg.sh
cat >> choose-ffmpeg.sh <<'EOF'
plat=darwin_arm64
ASSUME_YES=1
install_ffmpeg_local() { echo "requested local download"; }
dep_ffmpeg
EOF
RUNS_INTEL=no PATH="$work/detached-bin" /bin/sh choose-ffmpeg.sh >log
if grep -q 'requested local download' log; then fail "selected Intel ffmpeg on a native-only Mac"; fi
grep -q 'Apple Silicon' log || fail "missing native ffmpeg guidance"
RUNS_INTEL=yes PATH="$work/detached-bin" /bin/sh choose-ffmpeg.sh >log
grep -q 'requested local download' log || fail "skipped compatible local build"
mkdir brew-bin
printf '#!/bin/sh\necho "brew $*"\n' > brew-bin/brew
chmod +x brew-bin/brew
RUNS_INTEL=no PATH="$work/brew-bin:$work/detached-bin" /bin/sh choose-ffmpeg.sh >log
grep -q '^brew install ffmpeg$' log || fail "missed native Homebrew option"

sed '/^main "\$@"/d' "$installer" > choose-speech.sh
cat >> choose-speech.sh <<'EOF'
INSTALL_DIR="$TMPDIR/empty"
local_bin="$INSTALL_DIR"
choose() { echo whisper.cpp; }
dep_asr
EOF
PATH="$work/brew-bin:$work/detached-bin" /bin/sh choose-speech.sh >log
grep -Fxq 'brew install whisper.cpp' log || fail "missing current Homebrew speech formula"
if grep -q 'curl .*ggml-' log; then fail "offered a direct write into the speech cache"; fi
grep -q 'transcribe-a-recording.md' log || fail "no link to verified multilingual setup"
if grep -qi 'open Speech setup' log; then fail "advertised Speech setup before checking the installed commands"; fi

# Exercise the Linux architecture mapping and stop at the first local
# multimedia download. No release or helper archive leaves this fixture.
sed '/^main "\$@"/d' "$installer" > linux-ffmpeg.sh
cat >> linux-ffmpeg.sh <<'EOF'
uname() {
    case "$1" in -s) echo Linux ;; -m) echo "$cpu" ;; esac
}
fetch() { printf 'requested %s\n' "${1##*/}"; return 1; }
tmp=$TMPDIR
plat=$(platform)
ASSUME_YES=1
dep_ffmpeg
EOF
for mapping in x86_64:amd64 aarch64:arm64; do
    cpu="${mapping%:*}" PATH="$work/detached-bin" /bin/sh linux-ffmpeg.sh >log 2>errors
    grep -Fxq "requested ffmpeg-release-${mapping#*:}-static.tar.xz" log \
        || fail "wrong Linux ffmpeg archive for ${mapping%:*}"
done

# The optional download uses a disposable keyring. Exercise real status
# parsing with a local fixture. No external key lookup or archive is needed.
sed '/^main "\$@"/d' "$installer" > media-signature.sh
cat >> media-signature.sh <<'EOF'
tmp=$TMPDIR
INSTALL_DIR="$tmp"
fetch() { echo '{"zip":{"url":"https://test.invalid/helper.zip"}}' > "$2"; }
unzip() { touch unpacked; }
install() { touch "$tmp2/installed"; }
gpg() {
    case " $* " in
        *" --recv-keys "*) echo "$GNUPGHOME" > "$tmp2/home"; return 0 ;;
    esac
    prefix='[GNUPG:] VALIDSIG'
    fields='2026-01-01 1 0 4 0 1 10 00'
    case "$mode" in
        fail) echo "$prefix $EVERMEET_FPR $fields"; return 1 ;;
        other) echo "[GNUPG:] NOTVALIDSIG $EVERMEET_FPR $fields" ;;
        partial) echo "$prefix 1$EVERMEET_FPR $fields" ;;
        expired) echo "[GNUPG:] EXPKEYSIG"; echo "$prefix $EVERMEET_FPR $fields" ;;
        primary) echo "$prefix $EVERMEET_FPR $fields" ;;
        subkey) echo "$prefix 1234 $fields $EVERMEET_FPR" ;;
    esac
}
for mode in fail other partial expired primary subkey; do
    tmp2=$(mktemp -d "$tmp/helper.XXXXXX")
    if install_evermeet_tool ffmpeg; then
        case "$mode" in primary|subkey) : ;; *) echo "accepted $mode" >> "$tmp/verify-errors" ;; esac
    else
        case "$mode" in primary|subkey) echo "rejected $mode" >> "$tmp/verify-errors" ;; esac
    fi
    read -r keyring < "$tmp2/home"
    test ! -e "$keyring" || echo "left keyring" >> "$tmp/verify-errors"
    case "$mode" in
        primary|subkey) test -e "$tmp2/installed" || echo "missing helper" >> "$tmp/verify-errors" ;;
        *) test ! -e "$tmp2/unpacked" && test ! -e "$tmp2/installed" || echo "unpacked $mode" >> "$tmp/verify-errors" ;;
    esac
done
EOF
/bin/sh media-signature.sh >log 2>errors || fail "signature fixture"
if [ -s verify-errors ]; then
    while read -r problem; do fail "signature helper $problem"; done < verify-errors
fi

# Installing the missing converter must keep a working timestamp reader.
sed '/^main "\$@"/d' "$installer" > media-pair.sh
cat >> media-pair.sh <<'EOF'
tmp=$TMPDIR
ASSUME_YES=1
plat=$1
INSTALL_DIR="$TMPDIR/$plat-$2"
mkdir "$INSTALL_DIR"
if [ "$2" = existing ]; then
    echo existing > "$INSTALL_DIR/ffprobe"
    chmod +x "$INSTALL_DIR/ffprobe"
elif [ "$2" = ffmpeg ] || [ "$2" = ffprobe ]; then
    mkdir "$INSTALL_DIR/$2"
fi
fetch() { :; }
tar() { :; }
install() {
    if [ -d "$4" ]; then echo supplied > "$4/nested"
    else echo supplied > "$4"; chmod +x "$4"; fi
}
install_evermeet_tool() { install -m 0755 "$1" "$INSTALL_DIR/$1"; }
dep_ffmpeg
EOF
for plat in darwin_amd64 linux_arm64; do
    for expected in existing supplied; do
        PATH="$work/detached-bin" /bin/sh media-pair.sh "$plat" "$expected" >log 2>errors \
            || fail "$plat optional media setup"
        grep -qx supplied "$plat-$expected/ffmpeg" || fail "$plat missing converter"
        grep -qx "$expected" "$plat-$expected/ffprobe" || fail "$plat failed to keep $expected ffprobe"
    done
    for name in ffmpeg ffprobe; do
        PATH="$work/detached-bin" /bin/sh media-pair.sh "$plat" "$name" >log 2>errors \
            || fail "$plat optional $name conflict stopped installation"
        test ! -e "$plat-$name/$name/nested" || fail "$plat wrote into a directory named $name"
        grep -q "skipping $name" errors || fail "$plat did not explain the $name conflict"
        if [ "$name" = ffmpeg ]; then
            if grep -q 'Installed: .*ffmpeg' log; then fail "$plat reported unusable ffmpeg"; fi
        else
            grep -qx supplied "$plat-$name/ffmpeg" || fail "$plat skipped the available converter"
        fi
    done
done

mkdir failed-write
printf '#!/bin/sh\nexit 1\n' > failed-write/install
chmod +x failed-write/install
if PATH="$work/failed-write:$work/detached-bin" /bin/sh "$installer" --no-deps >log 2>&1; then
    fail "reported success after staging failed"
fi
grep -q -- '--dir' log || fail "no --dir hint on failed write"

sed 's|/dev/tty|closed-tty|g' "$installer" > detached.sh
# The yes/no prompt normally follows an explicit engine choice.
echo 'if ask "Install uv?"; then exit 1; fi' >> detached.sh
PATH="$work/detached-bin" /bin/sh detached.sh --dir detached </dev/null >log 2>errors \
    || fail "detached install aborted"
test ! -s errors || fail "detached install logged terminal errors"
test "$(grep -c '^Skipped\.' log)" = 2 || fail "missing optional dependency skips"
if grep -q 'brew install' log; then fail "suggested brew with no Homebrew"; fi
grep -q "macOS.*'testimony record'" log || fail "capture guidance omits platform"
test "$(detached/testimony version)" = "testimony $version" || fail "detached install failed"

# A repeat run before the next login must find the optional tools in --dir.
mkdir local-tools
touch local-tools/ffmpeg local-tools/whisperx
chmod +x local-tools/*
PATH="$work/detached-bin" /bin/sh "$installer" --yes --dir local-tools >log 2>errors \
    || fail "re-running the installer failed"
test ! -s errors || fail "retried dependency downloads during an upgrade"
grep -q 'ffmpeg: already installed' log || fail "missed local ffmpeg"
grep -q 'ASR: whisperx already installed' log || fail "missed local whisperx"
grep -iq 'browser.*whisper.cpp' log || fail "no browser engine guidance alongside whisperx"
grep -q 'ffprobe.*recording' log || fail "missing recording timestamp guidance without ffprobe"

# An interactive user needs to know which engine supports the browser
# before choosing between two installations. Stub the answers and tools.
sed '/^main "\$@"/d' "$installer" > speech-choice.sh
cat >> speech-choice.sh <<'EOF'
INSTALL_DIR="$PWD/unused"
local_bin=""
brew() { :; }
choose() { echo skip; }
dep_asr
EOF
PATH="$work/detached-bin" /bin/sh speech-choice.sh >log 2>errors || fail "unable to choose an engine"
grep -iq 'whisperx .*CLI' log || fail "WhisperX choice lacks CLI scope"
grep -iq 'whisper.cpp .*browser' log || fail "whisper.cpp choice lacks browser guidance"

# The speech engine's tool directory need not match Testimony's.
mkdir uv-bin
touch uv-bin/ffmpeg
cat > uv-bin/uv <<'EOF'
#!/bin/sh
dir="speech tools"
case "$*" in
    "tool dir --bin") printf '%s\n' "$dir" ;;
    "tool install whisperx")
        test ! -f "$dir/whisperx" || exit 1
        mkdir -p "$dir" && touch "$dir/whisperx" && chmod +x "$dir/whisperx" ;;
    *) exit 1 ;;
esac
EOF
chmod +x uv-bin/*
for attempt in first second; do
    PATH="$work/uv-bin:$work/detached-bin" /bin/sh "$installer" --yes --dir custom >log 2>errors \
        || fail "$attempt install with custom tool bin failed"
    test ! -s errors || fail "$attempt install retried a working speech engine"
    check_path_tip custom "$attempt install with custom tool bin" "$work/speech tools/whisperx"
done

# Failure to create temporary space for an optional dependency leaves a
# working Testimony binary. Both optional steps still have to run.
mkdir low-space
cat > low-space/mktemp <<'EOF'
#!/bin/sh
case "$2" in
    */testimony-install.XXXXXX|*/.testimony.staged.XXXXXX) exec "$TMPDIR/detached-bin/mktemp" "$@" ;;
    *) exit 1 ;;
esac
EOF
chmod +x low-space/mktemp
PATH="$work/low-space:$work/detached-bin" /bin/sh "$installer" --yes --dir limited >log 2>errors \
    || fail "optional dependency scratch failure aborted installation"
grep -q 'skipping ffmpeg' errors || fail "missing ffmpeg scratch failure"
grep -q 'skipping whisperx' errors || fail "missing whisperx scratch failure"
check_capture_tip limited "record clicks"
test "$(limited/testimony version)" = "testimony $version" || fail "missing binary on optional failure"

# A custom --dir can differ from the default user-local tool location.
mkdir -p "$HOME/.local/bin" custom-tools
touch "$HOME/.local/bin/whisperx" custom-tools/ffmpeg
chmod +x "$HOME/.local/bin/whisperx" custom-tools/ffmpeg
PATH="$work/detached-bin" /bin/sh "$installer" --yes --dir custom-tools >log 2>errors \
    || fail "custom --dir with an existing user-local engine"
test ! -s errors || fail "bootstrap attempted for an existing speech engine"
check_path_tip custom-tools "existing user-local speech engine" "$HOME/.local/bin/whisperx"

# A local whisper.cpp installation and media tools can be off PATH
# before the first login. A custom destination must not install them again.
local_home="$work/Alice's home"
tools="$local_home/.local/bin"
mkdir -p "$tools"
touch "$tools/ffmpeg" "$tools/ffprobe" "$tools/whisper-cli"
chmod +x "$tools/"*
HOME="$local_home" PATH="$work/detached-bin" /bin/sh "$installer" --yes --dir separate >log 2>errors \
    || fail "custom --dir with an existing local speech and media setup"
test ! -s errors || fail "bootstrap attempted for existing local tools"
grep -q 'ASR: whisper.cpp already installed' log || fail "missed user-local whisper.cpp"
grep -q 'ffmpeg: already installed' log || fail "missed user-local ffmpeg"
if grep -q 'whisperx is installed' log; then fail "named the wrong engine"; fi
check_path_tip separate "user-local speech and media" "$tools/whisper-cli" "$tools/ffmpeg" "$tools/ffprobe"
if grep -q 'Add ffprobe' log; then fail "suggested installing an available media helper"; fi
HOME="$local_home" PATH="${tools#"$work/"}:$work/detached-bin" /bin/sh "$installer" --yes --dir separate >log 2>errors \
    || fail "custom --dir with a relative helper directory on PATH"
test ! -s errors || fail "retried helpers found on a relative path"
check_path_tip separate "relative helper paths after cd" "$tools/whisper-cli" "$tools/ffmpeg" "$tools/ffprobe"

# A CLI engine on PATH must not hide the existing browser engine.
mkdir cli-helpers
touch cli-helpers/ffmpeg cli-helpers/ffprobe cli-helpers/whisperx
chmod +x cli-helpers/*
HOME="$local_home" PATH="$work/cli-helpers:$work/detached-bin" /bin/sh "$installer" --yes --dir both >log 2>errors \
    || fail "separate local browser engine"
test ! -s errors || fail "retried a speech or media tool found locally"
check_path_tip both "browser engine alongside whisperx" "$tools/whisper-cli"

# ffprobe can live apart from ffmpeg, and the speech tool in a third directory.
probe_home="$work/probe home"
mkdir -p "$probe_home/.local/bin"
touch "$probe_home/.local/bin/ffprobe"
chmod +x "$probe_home/.local/bin/ffprobe"
HOME="$probe_home" PATH="$work/uv-bin:$work/detached-bin" /bin/sh "$installer" --yes --dir split >log 2>errors \
    || fail "installation with split media tools"
test ! -s errors || fail "installation retried split media or speech tools"
check_path_tip split "separate tool paths" "$probe_home/.local/bin/ffprobe" "$work/speech tools/whisperx"

echo existing > "$dest/testimony"
export VERIFY_STATUS=1
refuse "attestation verification FAILED" --dir "$dest" --no-deps
grep -Fq 'go install ./cmd/testimony' log || fail "missing source install instructions"
grep -qx existing "$dest/testimony" || fail "replaced existing binary on verification error"
refuse "attestation verification FAILED" --dir absent/nested/bin --no-deps
test ! -e absent || fail "created destination before verifying release"
unset VERIFY_STATUS

# A release provides one checksum per archive. Reject ambiguous or
# malformed entries before unpacking and do not echo untrusted fields.
cp assets/SHA256SUMS original-sums
awk -v name="$asset" '$2 == name {print $1, name, "extra"}' original-sums > assets/SHA256SUMS
refuse "invalid checksum entry" --dir rejected-fields --no-deps
test ! -e rejected-fields || fail "installed from a malformed checksum entry"
cat original-sums original-sums > assets/SHA256SUMS
refuse "invalid checksum entry" --dir rejected-duplicate --no-deps
printf 'invalid-manifest-data  %s\n' "$asset" > assets/SHA256SUMS
refuse "invalid checksum entry" --dir rejected-format --no-deps
if grep -q 'invalid-manifest-data' log; then fail "echoed unverified manifest data"; fi
cp original-sums assets/SHA256SUMS
printf 'extra' >> "assets/$asset"
refuse "SHA-256 mismatch" --dir "$dest" --no-deps
grep -Fq 'go install ./cmd/testimony' log || fail "missing checksum error guidance"
grep -qx existing "$dest/testimony" || fail "replaced existing binary on checksum error"

# A good checksum does not make a link or empty member an executable.
mkdir linked empty missing
# The link resolves to a non-empty file already in the download directory.
ln -s SHA256SUMS linked/testimony
: > empty/testimony
: > missing/README
for content in linked empty missing; do
    member=testimony
    if [ "$content" = missing ]; then member=README; fi
    tar -czf "assets/$asset" -C "$content" "$member"
    (
        cd assets
        if command -v shasum >/dev/null; then shasum -a 256 "$asset"
        else sha256sum "$asset"
        fi > SHA256SUMS
    )
    refuse "non-empty regular file" --dir "invalid-$content" --no-deps
    test ! -e "invalid-$content" || fail "created destination for $content member"
done
exit "$failed"
