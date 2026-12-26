#!/usr/bin/env bash
# Package unsigned Terraform Registry assets. Only the tag workflow signs and publishes them.
set -euo pipefail
cd "$(dirname "$0")/.."
export LC_ALL=C TZ=UTC CGO_ENABLED=0

fail() { printf '%s\n' "$*" >&2; exit 1; }
mode=release
case "${1:-}" in
  --dry-run|--dry-run-all) mode=$1; shift ;;
esac
[[ $# -eq 1 ]] || fail "Usage: scripts/release.sh [--dry-run|--dry-run-all] vMAJOR.MINOR.PATCH"
tag=$1
stable='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
[[ $tag =~ $stable && $tag != v0.0.0 ]] || fail "Expected a stable version tag such as v0.1.0."
version=${tag#v}
name=terraform-provider-freshrss
prefix=${name}_${version}
platforms=(linux/amd64 linux/arm64 linux/arm darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 freebsd/amd64)
manifest=terraform-registry-manifest.json
jq -e '.version == 1 and .metadata.protocol_versions == ["6.0"]' "$manifest" >/dev/null ||
  fail "Expected a Terraform Registry manifest for protocol 6."

if [[ $mode == release ]]; then
  export GOWORK=off
  sdk=github.com/daeho-ro/freshrss-go-sdk
  mod=$(go mod edit -json)
  sdk_version=$(jq -r --arg path "$sdk" '.Require[] | select(.Path == $path) | .Version' <<<"$mod")
  [[ $sdk_version =~ $stable && $sdk_version != v0.0.0 ]] ||
    fail "Pin a released $sdk version in go.mod before tagging the provider."
  jq -e '(.Replace | length) == 0' <<<"$mod" >/dev/null ||
    fail "Remove go.mod replacements before releasing."
  [[ $(go list -mod=readonly -m -f '{{.Version}}' "$sdk") == "$sdk_version" ]] ||
    fail "The resolved SDK differs from the go.mod pin."
  go mod tidy -diff
  go mod verify
  go test -mod=readonly ./...
  go vet -mod=readonly ./...
  out="$PWD/.bin/release"
  mkdir -p .bin
  mkdir "$out" || fail "Use a fresh working tree with no previous .bin/release directory."
else
  # Keep local previews separate from release artifacts.
  out=$(mktemp -d "${TMPDIR:-/tmp}/freshrss-preview.XXXXXXXX")
  if [[ $mode == --dry-run ]]; then
    platforms=("$(go env GOHOSTOS)/$(go env GOHOSTARCH)")
  fi
fi

scratch=$(mktemp -d "${TMPDIR:-/tmp}/freshrss-package.XXXXXXXX")
trap 'rm -rf -- "$scratch"' EXIT
cp LICENSE "$scratch/LICENSE"
cp "$manifest" "$out/${prefix}_manifest.json"
for platform in "${platforms[@]}"; do
  os=${platform%/*}
  arch=${platform#*/}
  binary="${name}_${tag}"
  if [[ $os == windows ]]; then binary+=.exe; fi
  archive="$out/${prefix}_${os}_${arch}.zip"
  printf 'Building %s\n' "$platform"
  GOOS="$os" GOARCH="$arch" GOARM=6 go build -mod=readonly -trimpath -buildvcs=false \
    -ldflags="-s -w -X main.version=$version" -o "$scratch/$binary" .
  # Drop local paths, uid/gid and wall-clock timestamps from each ZIP.
  touch -t 200001010000.00 "$scratch/$binary" "$scratch/LICENSE"
  zip -q -X -j "$archive" "$scratch/$binary" "$scratch/LICENSE"
  unzip -tq "$archive"
done

cd "$out"
checksum="${prefix}_SHA256SUMS"
if command -v sha256sum >/dev/null; then
  hash=(sha256sum)
else
  hash=(shasum -a 256)
fi
"${hash[@]}" ./*.zip "./${prefix}_manifest.json" | sed 's|  \./|  |' > "$checksum"
"${hash[@]}" -c "$checksum"
printf 'Unsigned assets in %s\n' "$out"
