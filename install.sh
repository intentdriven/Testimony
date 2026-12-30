#!/bin/sh
# testimony installer — https://github.com/intentdriven/Testimony
#
# Usage (one line):
#   curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh
#
# Prefer to inspect first (recommended):
#   curl -fsSLO https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh
#   less install.sh && sh install.sh
#
# Passing flags through a pipe:
#   curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh -s -- --yes --dir "$HOME/bin"
#
# Flags:
#   -d, --dir DIR     install directory (default: ~/.local/bin, or $TESTIMONY_INSTALL_DIR
#                     when set — no admin rights needed)
#   -y, --yes         non-interactive: accept each dependency's default install
#                     choice (ffmpeg via brew if present or a compatible
#                     local build where available, whisperx via uv)
#       --no-deps     install the binary only; print dependency guidance and exit
#       --version V   install release V instead of the default
#   -h, --help        this text
#
# Trust model. The binary install downloads the platform tarball AND the release's
# published SHA256SUMS, and verifies the tarball against it (integrity — the bytes
# are exactly what the release published). When an AUTHENTICATED `gh` (the GitHub
# CLI) is available it ALSO runs `gh attestation verify` against the release
# workflow's SLSA build-provenance (authenticity — cryptographic proof the tarball
# was built by intentdriven/Testimony's own release.yml, the strong anchor). A gh that
# cannot attempt the verification — absent, too old to know attestations, or
# unable to establish its authentication (which an unreachable API also causes
# at the auth check) — means the install proceeds on the checksum alone, with
# a note saying so. Once the verification is attempted, any failure refuses
# the install, fail closed: a rejection, and equally a verification that
# could not complete, because mid-verification failure cannot be told apart
# from an attacker blocking it. Re-run when connectivity returns.
# No per-release hash is pinned in this script: the checksums are fetched from
# the release itself and the attestation binds them to the workflow.
# Everything installs into user-owned locations by default; sudo is never invoked.

set -eu

REPO="intentdriven/Testimony"
VERSION="v0.5.0"

# Pinned OpenPGP fingerprint of the evermeet.cx ffmpeg publisher key
# (Helmut K. C. Tessarek, key id 0x476C4B611A660874). The local-macOS ffmpeg
# path verifies the build's signature against THIS key only — never any key the
# signature happens to name — so an attacker-signed substitute build is refused.
EVERMEET_FPR="20F6EA3E0CFD6B4C53447A73476C4B611A660874"

INSTALL_DIR="${TESTIMONY_INSTALL_DIR:-}"
ASR_DIR=""
MEDIA_DIR=""
local_bin="${HOME:+$HOME/.local/bin}"
case "$local_bin" in ""|/*) ;; *) local_bin="$PWD/$local_bin" ;; esac
ASSUME_YES=0
NO_DEPS=0

say()  { printf '%s\n' "$*"; }
err()  { printf 'install.sh: %s\n' "$*" >&2; }
die()  { err "$*"; exit 1; }

# Keep a failed release check fatal. Building from a trusted checkout is
# an independent manual option, never an automatic fallback.
release_error() {
    err "$*"
    [ -n "$dir_arg" ] || exit 1 # Cannot print a source command without a quoted directory.
    die "To build from source, use Go 1.24 or later on macOS and Go 1.22 or later on Linux.
Run this in a trusted checkout of https://github.com/$REPO:
  ${dir_setup}GOBIN=$dir_arg go install ./cmd/testimony"
}

have() { command -v "$1" >/dev/null 2>&1; }
installed_in() { [ -n "$1" ] && [ -f "$1/$2" ] && [ -x "$1/$2" ]; }
escape_quotes() { printf '%s\n' "$1" | sed "s/'/'\\\\''/g"; }

# Keep each command copyable as one line. For a directory containing a
# newline, escape backslashes and line breaks, then have the receiving shell
# append a dot so command substitution cannot strip trailing newlines.
format_install_dir() {
    dir_label=$INSTALL_DIR
    dir_setup=""
    dir_arg=""
    have sed && have tr || return 0 # install_binary reports the missing utility.
    case "$INSTALL_DIR" in
        *'
'*)
            dir_label=$(printf '%s\n' "$INSTALL_DIR" |
                LC_ALL=C sed -e 's/\\/\\\\/g' -e '$!s/$/\\n/' | tr -d '\n')
            dir_setup="testimony_dir=\$(printf '%b.' '$(escape_quotes "$dir_label")') && "
            dir_arg='"${testimony_dir%.}"'
            testimony_cmd="${dir_setup}$dir_arg/testimony"
            ;;
        *)
            quoted=$(escape_quotes "$INSTALL_DIR")
            dir_arg="'$quoted'"
            testimony_cmd="'$quoted/testimony'"
            ;;
    esac
}

# Permissions on /dev/tty do not imply a controlling terminal. Treat a
# failed open, write, or read as no answer, without reading the script pipe.
prompt() {
    { printf '%s ' "$1" && IFS= read -r reply; } 2>/dev/null </dev/tty >/dev/tty
}

# Prompt via the terminal even when stdin is the pipe. Returns 0 for yes.
# With --yes, always yes. With no terminal at all, always the safe default (no).
ask() {
    [ "$ASSUME_YES" = 1 ] && return 0
    if prompt "$1 [y/N]"; then
        case "$reply" in [yY]|[yY][eE][sS]) return 0 ;; *) return 1 ;; esac
    fi
    return 1
}

# choose "Question" "option-a" "option-b" → prints the chosen word. When both
# options are the same word there is only one choice to offer, so it is rendered
# (and matched) once: [local/skip], never [local/local/skip].
choose() {
    q="$1"; a="$2"; b="$3"
    if [ "$ASSUME_YES" = 1 ]; then printf '%s' "$a"; return; fi
    if [ "$a" = "$b" ]; then opts="$a"; else opts="$a/$b"; fi
    if prompt "$q [$opts/skip]"; then
        case "$reply" in
            "$a") printf '%s' "$a" ;;
            "$b") printf '%s' "$b" ;;
            *)    printf 'skip' ;;
        esac
    else
        printf 'skip'
    fi
}

fetch() { # fetch URL FILE
    if have curl; then curl -fsSL -o "$2" "$1"
    elif have wget; then wget -qO "$2" "$1"
    else die "need curl or wget"
    fi
}

sha256_of() {
    # Capture the verifier's own status. A pipeline can hide a read error.
    if have shasum; then digest=$(shasum -a 256 < "$1") || return 1
    elif have sha256sum; then digest=$(sha256sum < "$1") || return 1
    else die "need shasum or sha256sum to verify the download"
    fi
    digest=${digest%%[[:space:]]*}
    case "$digest" in *[!0-9a-fA-F]*) return 1 ;; esac
    [ "${#digest}" = 64 ] || return 1
    printf '%s\n' "$digest"
}

# Only a known unsupported command or option qualifies for a legacy
# fallback. An inconclusive probe still requires real verification.
legacy_gh() {
    if gh attestation verify --help >"$tmp/gh-help" 2>&1; then
        grep -q 'gh attestation verify' "$tmp/gh-help" || return 1
        if grep -q -e '--signer-workflow' "$tmp/gh-help"; then
            return 1
        else
            # Only exit 1 means absent. A read error is inconclusive.
            [ "$?" -eq 1 ]
        fi
    else
        grep -qiE '^unknown command "(attestation|verify)" for "gh( attestation)?"' "$tmp/gh-help"
    fi
}

platform() {
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    arch=$(uname -m)
    case "$os" in darwin|linux) : ;; *) die "unsupported OS: $os (build from source: go build ./cmd/testimony)" ;; esac
    case "$arch" in
        arm64|aarch64) arch=arm64 ;;
        x86_64|amd64)  arch=amd64 ;;
        *) die "unsupported architecture: $arch" ;;
    esac
    printf '%s_%s' "$os" "$arch"
}

install_binary() {
    # Check the closest existing directory. Defer mkdir until verification succeeds.
    parent=$INSTALL_DIR
    while [ ! -e "$parent" ] && [ ! -L "$parent" ]; do
        parent=${parent%/*}
        [ -n "$parent" ] || parent=/
    done
    if [ ! -d "$parent" ]; then
        die "$parent is not a directory. Please choose another --dir"
    fi
    if [ ! -w "$parent" ] || [ ! -x "$parent" ]; then
        die "cannot write to $parent. Please choose another --dir"
    fi
    # mv treats an existing directory as a container for the staged file.
    [ ! -d "$INSTALL_DIR/testimony" ] || die "$dir_label/testimony is a directory; choose another --dir"
    for utility in tar install awk mkdir mv rm grep sed mktemp tr uname; do
        have "$utility" || release_error "need the '$utility' utility to install a release archive"
    done
    have shasum || have sha256sum || release_error "need shasum or sha256sum to verify the download"
    have curl || have wget || release_error "need curl or wget to download a release archive"
    plat=$(platform)
    tarball="testimony_${VERSION}_${plat}.tar.gz"
    base="https://github.com/$REPO/releases/download/$VERSION"

    tmp=$(mktemp -d "${TMPDIR:-/tmp}/testimony-install.XXXXXX") \
        || release_error "cannot create a temporary directory. Check TMPDIR and available disk space."
    # Only these two private directories belong to this invocation.
    # Optional helpers use the download directory for scratch space.
    stage_dir=""
    trap 'rm -rf -- "$tmp" ${stage_dir:+"$stage_dir"}' EXIT
    trap 'exit 130' INT TERM

    say "Downloading $tarball ..."
    # A bad --version (or a platform the release never published) surfaces from
    # curl/wget as a bare 404 in the middle of "Downloading". Name the actual
    # cause instead. Still fail-closed: die exits non-zero, nothing is retried.
    fetch "$base/$tarball" "$tmp/$tarball" || release_error "could not download $tarball
  Check connectivity and that release \"$VERSION\" has a $plat asset at
    $base/$tarball
  Release tags are of the form vX.Y.Z (note the leading 'v').
  Releases: https://github.com/$REPO/releases"

    # Integrity: verify the tarball against the release's published SHA256SUMS.
    # No hash is pinned in this script — it is fetched from the release itself.
    say "Downloading SHA256SUMS ..."
    fetch "$base/SHA256SUMS" "$tmp/SHA256SUMS" || release_error "could not download SHA256SUMS from $base"
    # Only the selected archive needs an entry. Reject ambiguity and
    # malformed fields without copying manifest text to the terminal.
    want=$(LC_ALL=C awk -v f="$tarball" '
        $2 == f {
            if (seen++ || NF != 2 || length($1) != 64 || $1 ~ /[^0-9a-fA-F]/) exit 1
            print tolower($1)
        }
    ' "$tmp/SHA256SUMS") || release_error "invalid checksum entry for $tarball in SHA256SUMS"
    [ -n "$want" ] || release_error "no entry for $tarball in SHA256SUMS"
    got=$(sha256_of "$tmp/$tarball") || release_error "could not compute SHA-256 for $tarball"
    [ "$got" = "$want" ] || release_error "SHA-256 mismatch for $tarball
  expected: $want
  got:      $got
Refusing to install."
    say "SHA-256 verified against the release's SHA256SUMS: $got"

    # Authenticity: when the GitHub CLI is available, verify the tarball's SLSA
    # build-provenance attestation — cryptographic proof it was built by this
    # repo's release workflow, not merely that its bytes match a fetched manifest
    # (which an attacker who replaced BOTH the tarball and SHA256SUMS could forge).
    # --signer-workflow binds acceptance to release.yml specifically, not any
    # workflow in the repo. Without gh, proceed on the checksum with a printed note.
    #
    # A gh that CANNOT ATTEMPT the verification is the checksum-only case, not a
    # provenance failure: `gh attestation verify` refuses to run unauthenticated
    # (exit 4, before any verification), and a gh predating the attestation
    # command or --signer-workflow fails the same way — treating those as
    # "attestation FAILED" made a freshly `brew install`ed gh strictly worse
    # than no gh at all, refusing a tarball whose checksum had just verified.
    # Once the verification is attempted, every failure refuses the install,
    # fail closed — a rejected attestation, and equally a verification that
    # fails mid-way (network, API outage): at that point an inconclusive
    # answer cannot be told apart from one an attacker is blocking. The auth
    # check above draws the attempt boundary: a gh whose authentication
    # cannot be established — which an unreachable API also causes — is the
    # checksum-fallback case, with a note naming it. gh's own output is shown
    # instead of being swallowed.
    if have gh && ! gh auth status --hostname github.com >/dev/null 2>&1; then
        say "NOTE: 'gh' is installed but not authenticated — installed on the checksum alone."
        say "      'gh attestation verify' needs an authenticated gh; run 'gh auth login'"
        say "      (or set GH_TOKEN) and re-run to also verify SLSA build-provenance."
    elif have gh && legacy_gh; then
        say "NOTE: this gh lacks 'attestation verify --signer-workflow'. Installed on the checksum alone."
        say "      Update gh (https://cli.github.com) and re-run to also verify build provenance."
    elif have gh; then
        say "Verifying SLSA build-provenance attestation with gh ..."
        if gh attestation verify "$tmp/$tarball" \
               --repo "$REPO" \
               --signer-workflow "$REPO/.github/workflows/release.yml" >"$tmp/attest.log" 2>&1; then
            say "Provenance verified: built by $REPO/.github/workflows/release.yml"
        else
            sed 's/^/  gh: /' "$tmp/attest.log" >&2
            release_error "attestation verification FAILED for $tarball
  gh could not confirm this tarball was built by $REPO's release workflow.
Refusing to install."
        fi
    else
        say "NOTE: 'gh' (GitHub CLI) not found — installed on the checksum alone."
        say "      Install gh to also verify SLSA build-provenance (authenticity):"
        say "        https://cli.github.com  — then re-run this installer."
    fi

    if ! tar -xzf "$tmp/$tarball" -C "$tmp" testimony 2>"$tmp/extract.log" ||
       [ -L "$tmp/testimony" ] || [ ! -f "$tmp/testimony" ] || [ ! -s "$tmp/testimony" ]; then
        release_error "cannot extract testimony as a non-empty regular file from $tarball"
    fi
    # Prove the binary runs and is the release it claims BEFORE it replaces
    # anything: a failing command substitution inside say's argument does not
    # trip `set -e`, so an unrunnable binary (a wrong-platform asset)
    # previously replaced the installed one and printed "Installed: ... ()"
    # at exit 0. The probe runs from a staged copy inside INSTALL_DIR — the
    # download's temp directory may sit on a noexec mount (a hardened /tmp,
    # a noexec TMPDIR), where executing "$tmp/testimony" fails for a
    # perfectly good binary — and only the verified copy is renamed onto the
    # final name, so a refusal leaves any previously installed binary
    # untouched. Every published release, including the pre-workflow v0.1.0
    # (hand-built and hand-stamped before the release workflow existed),
    # prints its own tag here; only a genuinely unstamped dev build reports
    # "testimony dev" and is refused.
    mkdir -p "$INSTALL_DIR" || die "cannot create $dir_label. Please choose another --dir"
    stage_dir=$(mktemp -d "$INSTALL_DIR/.testimony.staged.XXXXXX") || {
        stage_dir=""
        die "cannot stage the executable in $dir_label. Please choose another --dir"
    }
    staged="$stage_dir/testimony"
    install -m 0755 "$tmp/testimony" "$staged" || die "cannot write to $dir_label. Please choose another --dir"
    installed_version="$("$staged" version)" || release_error "the release binary failed to run from $dir_label: $tarball
  Check that this archive matches your platform and that the destination permits executables."
    [ "$installed_version" = "testimony $VERSION" ] || release_error "the release binary reports \"$installed_version\", expected \"testimony $VERSION\"; refusing to install it"
    mv -f "$staged" "$INSTALL_DIR/testimony"
    say "Installed: $dir_label/testimony ($installed_version)"
}

# Some shells expand relative PATH entries in command -v. Only recommend
# a bare command if changing directories still finds the same executable.
stable_on_path() {
    current=$(command -v "$1" || true)
    case "$current" in /*) ;; *) return 1 ;; esac
    (cd "$tmp" && [ "$(command -v "$1" || true)" -ef "$current" ])
}

# Include helper directories in the same export, keeping Testimony first.
path_tip() {
    if stable_on_path testimony && [ "$current" -ef "$INSTALL_DIR/testimony" ]; then
        testimony_cmd="testimony"
        [ -n "$MEDIA_DIR$ASR_DIR" ] || return 0
    elif [ -n "$current" ]; then
        say "NOTE: 'testimony' currently resolves to $current."
    else
        say "NOTE: $dir_label is not on your PATH."
    fi
    case "$INSTALL_DIR$MEDIA_DIR$ASR_DIR" in
        *:*) say "A directory containing ':' cannot be added to PATH. Choose another --dir or use the full path."
             if [ "$NO_DEPS" = 0 ]; then say "  $testimony_cmd --help"; fi
             return 0 ;;
    esac
    quoted=$dir_arg
    last_dir=$INSTALL_DIR
    for extra_dir in "$MEDIA_DIR" "$ASR_DIR"; do
        [ -n "$extra_dir" ] || continue
        [ "$extra_dir" -ef "$last_dir" ] && continue
        say "Include $extra_dir on PATH to use the local tools from any directory."
        quoted="$quoted:'$(escape_quotes "$extra_dir")'"
        last_dir=$extra_dir
    done
    case "${SHELL:-}" in
        */zsh)  say "Run this line and add it to ~/.zshrc for future shells." ;;
        */bash) say "Run this line and add it to ~/.bashrc for future shells." ;;
        *)      say "In a POSIX shell, run this line and add it to your shell's startup file." ;;
    esac
    # Keep directory names literal and expand PATH when the line is used.
    say "  ${dir_setup}export PATH=$quoted:\"\$PATH\""
}

# --- dependencies -----------------------------------------------------------
# record's capture needs ffmpeg (so does transcribe -audio's conversion; a bare
# transcribe needs none), and transcribe needs one ASR engine (WhisperX
# preferred, whisper.cpp works too). Clicks alone need neither. Local
# options never require admin rights; brew needs a Homebrew install but not
# sudo on default setups.

media_installed() {
    if stable_on_path "$1"; then return 0; fi
    if installed_in "$INSTALL_DIR" "$1"; then
        current="$INSTALL_DIR/$1"
    elif installed_in "$local_bin" "$1"; then
        MEDIA_DIR=$local_bin
        current="$local_bin/$1"
    else
        return 1
    fi
}

dep_ffmpeg() {
    if media_installed ffmpeg; then
        say "ffmpeg: already installed ($current)"
        if ! media_installed ffprobe; then
            say "Add ffprobe to PATH to read recording timestamps with 'testimony transcribe -audio'."
        fi
        return
    fi
    say ""
    say "On macOS, 'testimony record' uses ffmpeg for audio and screen capture."
    say "'testimony transcribe -audio' uses ffmpeg to convert external recordings."
    # The macOS static provider publishes Intel binaries only. Test
    # compatibility with a system executable before offering a download.
    if [ "$plat" = darwin_arm64 ] && ! arch -x86_64 /usr/bin/true >/dev/null 2>&1; then
        say "The local ffmpeg build is Intel-only. This Mac needs a native Apple Silicon build."
        if ! have brew; then
            say "Skipped. Add native ffmpeg and ffprobe to PATH for recording and conversion."
            return
        fi
        c=$(choose "Install ffmpeg via" "brew" "brew")
    elif have brew; then
        c=$(choose "Install ffmpeg via" "brew" "local")
    else
        c=$(choose "Install ffmpeg (no Homebrew found)" "local" "local")
    fi
    case "$c" in
        brew) brew install ffmpeg || err "brew install ffmpeg failed; skipping ffmpeg (later: brew install ffmpeg)" ;;
        local) install_ffmpeg_local ;;
        skip)
            if have brew; then say "Skipped. Later: brew install ffmpeg  (or re-run this installer)"
            else say "Skipped. To install ffmpeg later, re-run this installer and choose local."
            fi ;;
    esac
}

# install_evermeet_tool NAME — fetch evermeet.cx's separately-published static
# build of NAME (ffmpeg or ffprobe: each is its own info/NAME/release download,
# the ffmpeg zip does not carry ffprobe), verify it against the pinned publisher
# key when gpg is available, and install it into $INSTALL_DIR. evermeet.cx
# publishes a GPG signature (.sig) per build; verification refuses on a bad or
# wrong-key signature. Returns non-zero after its own err message on any
# failure, leaving the caller to decide whether the loss is fatal to the
# branch. Uses $tmp2 for scratch space.
install_evermeet_tool() {
    tool="$1"
    say "Fetching static $tool build (evermeet.cx) ..."
    fetch "https://evermeet.cx/ffmpeg/info/$tool/release" "$tmp2/$tool-info.json" \
        || { err "could not reach evermeet.cx; skipping $tool"; return 1; }
    u=$(sed -n 's/.*"zip":{"url":"\([^"]*\)".*/\1/p' "$tmp2/$tool-info.json" | head -1)
    [ -n "$u" ] || { err "could not parse evermeet.cx response; skipping $tool"; return 1; }
    fetch "$u" "$tmp2/$tool.zip" \
        || { err "$tool download failed; skipping $tool"; return 1; }
    if have gpg; then
        fetch "$u.sig" "$tmp2/$tool.zip.sig" \
            || { err "could not fetch the $tool signature; refusing this unverifiable build"; return 1; }
        # Import ONLY the pinned publisher key into a throwaway keyring,
        # then verify against it. --auto-key-retrieve is never used: it
        # would fetch whatever key the (attacker-supplied) signature
        # names and accept a build signed by that key. We also assert the
        # good signature's VALIDSIG carries the pinned fingerprint, so a
        # signature made by any other key is rejected. Fail closed.
        gnupg=$(mktemp -d "$tmp/testimony-gpg.XXXXXX") \
            || { err "cannot create temporary keyring, skipping $tool"; return 1; }
        # VALIDSIG names the signing key in field 3 and, for a signing
        # subkey, its primary key in field 12. Expired keys can also
        # produce VALIDSIG, so require a successful, clean verification.
        if GNUPGHOME="$gnupg" gpg --batch --no-auto-key-retrieve \
                --keyserver hkps://keys.openpgp.org --recv-keys "$EVERMEET_FPR" >/dev/null 2>&1 &&
           GNUPGHOME="$gnupg" gpg --batch --no-auto-key-retrieve --status-fd 1 \
                --verify "$tmp2/$tool.zip.sig" "$tmp2/$tool.zip" >"$gnupg/status" 2>/dev/null &&
           awk -v key="$EVERMEET_FPR" '
               $1 != "[GNUPG:]" { next }
               $2 == "VALIDSIG" && NF >= 11 && ($3 == key || $12 == key) { valid = 1 }
               $2 ~ /^(BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|FAILURE)$/ { bad = 1 }
               END { exit !(valid && !bad) }
           ' "$gnupg/status"; then
            rm -rf "$gnupg"
            say "$tool GPG signature verified (pinned evermeet key $EVERMEET_FPR)."
        else
            rm -rf "$gnupg"
            err "$tool GPG signature verification FAILED. Refusing this build."
            return 1
        fi
    else
        say "WARNING: gpg not found — installing this $tool build unverified"
        say "         (its signature is at $u.sig)."
    fi
    (cd "$tmp2" && unzip -q "$tool.zip") \
        || { err "could not unpack $tool; skipping $tool"; return 1; }
    install -m 0755 "$tmp2/$tool" "$INSTALL_DIR/$tool" \
        || { err "could not install $tool into $INSTALL_DIR; skipping $tool"; return 1; }
}

# install treats a directory destination as a request to create a file
# inside it. Never replace an unrelated file or follow a dangling link.
media_destination_free() {
    if [ -e "$INSTALL_DIR/$1" ] || [ -L "$INSTALL_DIR/$1" ]; then
        err "$INSTALL_DIR/$1 is occupied; skipping $1"
        return 1
    fi
}

install_ffmpeg_local() {
    media_destination_free ffmpeg || return 0
    tmp2=$(mktemp -d "$tmp/testimony-ffmpeg.XXXXXX") \
        || { err "cannot create temporary directory, skipping ffmpeg"; return 0; }
    # Reuse the platform and architecture selected for the Testimony archive.
    case "$plat" in
        darwin_*)
            # Every fetch/unpack in the helper is guarded with the
            # err-skip-return convention: ffmpeg is an OPTIONAL dependency, and
            # under `set -eu` an unguarded failure would abort the whole
            # installer with the child's raw exit code, skipping the ASR step
            # and the closing guidance (install_binary's EXIT trap still
            # sweeps $tmp2, so nothing leaks — but the abort itself is still
            # the wrong outcome for an optional dependency).
            install_evermeet_tool ffmpeg || { rm -rf "$tmp2"; return; }
            # ffprobe ships as its own evermeet download, never inside the
            # ffmpeg zip. transcribe -audio uses it to derive the
            # audio-to-session offset from a recording's creation_time tag;
            # without it that derivation silently falls back to 0 — the gap
            # the Linux branch below already closes from its shared tarball.
            # Best-effort: ffmpeg itself already succeeded above, so a failure
            # here only loses offset derivation, not the conversion this
            # function exists to provide.
            if ! media_installed ffprobe && media_destination_free ffprobe; then
                install_evermeet_tool ffprobe \
                    || err "ffprobe unavailable; offset derivation for transcribe -audio will fall back to 0"
            fi
            ;;
        linux_*)
            ja=${plat#linux_}
            say "Fetching static ffmpeg build (johnvansickle.com) ..."
            fetch "https://johnvansickle.com/ffmpeg/releases/ffmpeg-release-${ja}-static.tar.xz" "$tmp2/ffmpeg.tar.xz" \
                || { err "ffmpeg download failed; skipping ffmpeg"; rm -rf "$tmp2"; return; }
            fetch "https://johnvansickle.com/ffmpeg/releases/ffmpeg-release-${ja}-static.tar.xz.md5" "$tmp2/ffmpeg.md5" || true
            if [ -s "$tmp2/ffmpeg.md5" ] && have md5sum; then
                (cd "$tmp2" && sed 's| .*ffmpeg-release.*| ffmpeg.tar.xz|' ffmpeg.md5 | md5sum -c -) \
                    || { err "ffmpeg md5 mismatch; skipping"; rm -rf "$tmp2"; return; }
                say "ffmpeg md5 verified (upstream publishes md5 only)."
            else
                say "WARNING: could not verify the static ffmpeg build; installing unverified."
            fi
            tar -xJf "$tmp2/ffmpeg.tar.xz" -C "$tmp2" \
                || { err "could not unpack ffmpeg; skipping ffmpeg"; rm -rf "$tmp2"; return; }
            install -m 0755 "$tmp2"/ffmpeg-*-static/ffmpeg "$INSTALL_DIR/ffmpeg" \
                || { err "could not install ffmpeg into $INSTALL_DIR; skipping ffmpeg"; rm -rf "$tmp2"; return; }
            # The same tarball also carries ffprobe, which transcribe -audio
            # uses to derive the audio-to-session offset from a recording's
            # creation_time tag; install it too so that derivation does not
            # silently fall back to 0 for lack of the binary. Best-effort:
            # ffmpeg itself already succeeded above, so a failure here only
            # loses offset derivation, not the conversion this function exists
            # to provide.
            if ! media_installed ffprobe && media_destination_free ffprobe; then
                install -m 0755 "$tmp2"/ffmpeg-*-static/ffprobe "$INSTALL_DIR/ffprobe" \
                    || err "could not install ffprobe into $INSTALL_DIR; offset derivation for transcribe -audio will fall back to 0"
            fi
            ;;
    esac
    rm -rf "$tmp2"
    say "Installed: $INSTALL_DIR/ffmpeg (user-local, no admin rights needed)"
}

dep_asr() {
    if stable_on_path whisper-cli || installed_in "$INSTALL_DIR" whisper-cli; then
        say "ASR: whisper.cpp already installed"
        return
    fi
    if installed_in "$local_bin" whisper-cli; then
        ASR_DIR=$local_bin
        say "ASR: whisper.cpp already installed"
        return
    fi
    if stable_on_path whisperx || installed_in "$INSTALL_DIR" whisperx; then
        say "ASR: whisperx already installed"
        return
    fi
    if installed_in "$local_bin" whisperx; then
        ASR_DIR=$local_bin
        say "ASR: whisperx already installed"
        return
    fi
    say ""
    say "'testimony transcribe' needs one local ASR engine:"
    say "  whisperx    — CLI only, word-level timestamps (Python via uv)"
    if have brew; then
        say "  whisper.cpp — browser and CLI, segment-level timestamps (Homebrew and a model file)"
        c=$(choose "Install" "whisperx" "whisper.cpp")
    else
        say "  For browser transcription, set up whisper.cpp separately."
        c=$(choose "Install (no Homebrew found)" "whisperx" "whisperx")
    fi
    case "$c" in
        whisperx)
            # Leave PATH unchanged so the final instructions reflect the
            # caller's shell, including when uv installs itself during this run.
            uv_cmd=uv
            if ! have uv && installed_in "$local_bin" uv; then uv_cmd="$local_bin/uv"; fi
            if ! have "$uv_cmd"; then
                if ask "whisperx installs via uv (user-local, no admin). Install uv first (astral.sh installer)?"; then
                    # Download+execute inside a private mktemp -d, not a fixed
                    # /tmp/uv-install.sh: a predictable, world-writable path lets
                    # a local attacker on a shared host pre-plant a symlink or win
                    # the write→exec race and run their own code as the user.
                    uvd=$(mktemp -d "$tmp/testimony-uv.XXXXXX") \
                        || { err "cannot create temporary directory, skipping whisperx"; return 0; }
                    fetch "https://astral.sh/uv/install.sh" "$uvd/uv-install.sh" \
                        || { err "could not download the uv installer; skipping whisperx (later: uv tool install whisperx)"; rm -rf "$uvd"; return; }
                    sh "$uvd/uv-install.sh" \
                        || { err "uv installation failed; skipping whisperx (later: uv tool install whisperx)"; rm -rf "$uvd"; return; }
                    rm -rf "$uvd"
                    if installed_in "$local_bin" uv; then uv_cmd="$local_bin/uv"; fi
                else
                    say "Skipped. Later: uv tool install whisperx   (or: pipx install whisperx)"
                    return
                fi
            fi
            uv_bin=$("$uv_cmd" tool dir --bin 2>/dev/null) || uv_bin=""
            case "$uv_bin" in
                "") uv_bin=$local_bin ;;
                /*) ;;
                *)  uv_bin="$PWD/$uv_bin" ;;
            esac
            if installed_in "$uv_bin" whisperx; then
                say "ASR: whisperx already installed"
            else
                "$uv_cmd" tool install whisperx \
                    || { err "whisperx installation failed; later: uv tool install whisperx (or: pipx install whisperx)"; return; }
                say "whisperx installed (user-local). First run downloads its models."
            fi
            if ! stable_on_path whisperx && installed_in "$uv_bin" whisperx && ! [ "$uv_bin" -ef "$INSTALL_DIR" ]; then
                ASR_DIR=$uv_bin
            fi
            ;;
        whisper.cpp)
            brew install whisper.cpp \
                || { err "brew install whisper.cpp failed; later: brew install whisper.cpp"; return; }
            say ""
            say "whisper.cpp needs a model."
            say "For the default multilingual model (large-v3-turbo), copy the verified download command from"
            say "  https://github.com/intentdriven/Testimony/blob/main/docs/how-to/transcribe-a-recording.md#whispercpp-segment-level-timestamps"
            ;;
        skip)
            if have brew; then say "Skipped. Later: uv tool install whisperx   or   brew install whisper.cpp"
            else say "Skipped. To install a speech engine later, re-run this installer and choose whisperx."
            fi ;;
    esac
}

# The help text is embedded rather than sed-extracted from "$0": through the
# documented pipe invocation $0 is the shell's own argv[0] ("sh", or a path
# like /bin/sh whose bytes sed would happily print), not this script.
usage() {
    cat <<'EOF'
testimony installer — https://github.com/intentdriven/Testimony

Usage (one line):
  curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh

Passing flags through a pipe:
  curl -fsSL https://raw.githubusercontent.com/intentdriven/Testimony/main/install.sh | sh -s -- --yes --dir "$HOME/bin"

Flags:
  -d, --dir DIR     install directory (default: ~/.local/bin, or $TESTIMONY_INSTALL_DIR
                    when set — no admin rights needed)
  -y, --yes         non-interactive: accept each dependency's default install
                    choice (ffmpeg via brew if present or a compatible
                    local build where available, whisperx via uv)
      --no-deps     install the binary only; print dependency guidance and exit
      --version V   install release V instead of the default
  -h, --help        this text
EOF
}

# Compact help indents command rows by two spaces. Older releases include
# the executable name and may wrap a description onto a line starting "open".
lists_command() {
    printf '%s\n' "$command_list" | grep -Eq "^  (testimony )?$1([[:space:]]|$)"
}

main() {
    while [ $# -gt 0 ]; do
        case "$1" in
            -d|--dir)
                case "${2:-}" in ""|-*) die "--dir needs a value (try --help)" ;; esac
                INSTALL_DIR="$2"; shift 2 ;;
            -y|--yes)  ASSUME_YES=1; shift ;;
            --no-deps) NO_DEPS=1; shift ;;
            --version)
                case "${2:-}" in ""|-*) die "--version needs a value (try --help)" ;; esac
                VERSION="$2"; shift 2 ;;
            -h|--help) usage; exit 0 ;;
            *) die "unknown flag: $1 (try --help)" ;;
        esac
    done

    # The tag is one component of both a URL and a local archive name.
    case "$VERSION" in
        ""|.|..|*[!a-zA-Z0-9._+-]*) die "invalid release tag for --version (expected vX.Y.Z)" ;;
    esac
    if [ -z "$INSTALL_DIR" ]; then
        [ -n "${HOME:-}" ] || die "HOME is unavailable; pass --dir DIR to choose an install directory"
        INSTALL_DIR="$HOME/.local/bin"
    fi
    # A relative PATH entry stops working as soon as the user changes directory.
    case "$INSTALL_DIR" in /*) ;; *) INSTALL_DIR="$PWD/$INSTALL_DIR" ;; esac

    format_install_dir
    say "testimony installer — release $VERSION, install dir $dir_label"
    install_binary

    if [ "$NO_DEPS" = 0 ]; then
        dep_ffmpeg
        dep_asr
    fi
    path_tip
    say ""
    root_flag=""
    case "${HOME:-}" in
        /*) : ;;
        *) root_flag=" -out ./sessions" ;;
    esac
    # Ask the installed release which commands it supports, without
    # opening a browser, creating a session or requiring speech tools.
    command_list=$("$INSTALL_DIR/testimony" --help 2>/dev/null) || command_list=""
    browser=""
    if lists_command open; then browser=open
    elif lists_command ui; then browser=ui
    fi
    if [ -n "$browser" ]; then
        say "Open your local session library in a browser"
        say "  $testimony_cmd $browser$root_flag"
        say "For browser transcription, open Speech setup to check whisper.cpp and its model."
        say ""
    fi
    if lists_command sample; then
        say "Try the offline sample without a microphone or speech tools"
        say "  $testimony_cmd sample$root_flag"
        say ""
    fi

    if [ "$NO_DEPS" = 1 ]; then
        say "Dependencies skipped (--no-deps). On macOS, 'testimony record' needs ffmpeg."
        say "'testimony transcribe' needs whisperx or whisper.cpp (and ffmpeg with -audio)."
        say "To see the available commands, run"
        say "  $testimony_cmd --help"
        exit 0
    fi

    clicks=""
    if lists_command "record clicks"; then clicks="record clicks"
    elif lists_command demo; then clicks=demo
    fi
    if [ -n "$clicks" ]; then
        say "For clicks only, run"
        say "  $testimony_cmd $clicks$root_flag"
    fi
    say "On macOS with ffmpeg on PATH, capture voice and clicks together with"
    say "  $testimony_cmd record -demo$root_flag"
}

main "$@"
