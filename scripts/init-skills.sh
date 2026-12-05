#!/usr/bin/env bash
set -euo pipefail

usage() { printf '%s\n' 'Usage: bash scripts/init-skills.sh' 'Install the pinned third-party Agent Skills into this checkout only.'; }
die() { printf 'init-skills: %s\n' "$*" >&2; exit 1; }
case $# in
  0) ;;
  1) if [[ $1 == --help || $1 == -h ]]; then usage; exit 0; else usage >&2; exit 1; fi ;;
  *) usage >&2; exit 1 ;;
esac

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd -- "$root"
[[ ! -L .agents && ! -L .agents/skills ]] || die 'refusing a symlinked project skills directory'
for tool in git curl tar diff; do
  command -v "$tool" >/dev/null || die "missing prerequisite: $tool"
done
if command -v sha256sum >/dev/null; then
  checksum() { sha256sum < "$1"; }
elif command -v shasum >/dev/null; then
  checksum() { shasum -a 256 < "$1"; }
else
  die 'missing prerequisite: sha256sum or shasum'
fi

scratch=$(mktemp -d "${DELTA_SCRATCH_DIR:-${TMPDIR:-/tmp}}/go-im-skills.XXXXXX")
trap 'rm -rf -- "$scratch"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
names=()

stage_source() {
  local repo=$1 commit=$2 expected=$3
  shift 3
  local prefix="${repo##*/}-$commit" archive="$scratch/${repo##*/}.tar.gz"
  local sum skill name
  local paths=("$prefix/LICENSE")
  printf 'Fetching %s @ %s\n' "$repo" "$commit"
  curl -fsSL --retry 1 --connect-timeout 15 --max-time 120 \
    "https://codeload.github.com/$repo/tar.gz/$commit" -o "$archive"
  sum=$(checksum "$archive")
  [[ ${sum%% *} == "$expected" ]] || die "archive checksum mismatch: $repo"
  for skill in "$@"; do paths+=("$prefix/skills/$skill"); done
  # Only extract selected directories and their license; never execute upstream files.
  tar -xz -C "$scratch" "${paths[@]}" < "$archive"
  for skill in "$@"; do
    name=${skill##*/}
    [[ -f $scratch/$prefix/skills/$skill/SKILL.md ]] || die "missing SKILL.md: $repo/$skill"
    grep -Fxq "name: $name" "$scratch/$prefix/skills/$skill/SKILL.md" || die "unexpected skill name: $repo/$skill"
    mv -- "$scratch/$prefix/skills/$skill" "$scratch/$name"
    cp -- "$scratch/$prefix/LICENSE" "$scratch/$name/UPSTREAM-LICENSE"
    names+=("$name")
  done
}

# Review the selected files before updating a commit and its archive checksum together.
stage_source mattpocock/skills 16a2a5cd00b4416f673f4ff38c7971a04dd708e7 \
  6e633c047b25c113f243dbec255908c6e0c4f440e3eb8c549a6cee5c1275002e \
  productivity/grilling engineering/codebase-design engineering/tdd engineering/diagnosing-bugs
stage_source samber/cc-skills-golang 545e9d9aaf00df6a5ac8ff6c7bb3f977a6621bbf \
  c30e89d3213402f141338b6e6775aa4273274d607c8c71562ba01384b7a145cd \
  golang-code-style golang-error-handling golang-context golang-concurrency golang-testing

# Preflight both sources before writing; never replace a local or tracked skill.
missing=()
for name in "${names[@]}"; do
  dest=".agents/skills/$name"
  tracked=$(git ls-files -- "$dest")
  [[ -z $tracked ]] || die "refusing tracked destination: $dest"
  git check-ignore -q --no-index -- "$dest/SKILL.md" || die "destination is not Git-ignored: $dest"
  [[ ! -L $dest ]] || die "refusing symlinked destination: $dest"
  if [[ -e $dest ]]; then
    diff -qr -- "$scratch/$name" "$dest" || die "existing skill differs: $dest (review and move it aside before reinstalling)"
    printf 'Already installed: %s\n' "$name"
  else
    missing+=("$name")
  fi
done

mkdir -p -- .agents/skills
for name in "${missing[@]}"; do
  dest=".agents/skills/$name"
  mkdir -- "$dest" # Fail rather than overwrite if another process created it.
  cp -R -- "$scratch/$name/." "$dest/"
  printf 'Installed: %s\n' "$name"
done
