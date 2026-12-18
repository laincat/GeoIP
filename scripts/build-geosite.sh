#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
mkdir -p data output

if [[ ${1:-} != --reuse-inputs ]]; then
  revision=$(git ls-remote https://github.com/laincat/Rules.git "${RULES_BRANCH:-main}" | awk 'NR==1 {print $1}')
  [[ $revision =~ ^[0-9a-f]{40}$ ]] || { echo 'Cannot resolve Rules revision' >&2; exit 1; }
  echo "Rules revision $revision"
  stage=$(mktemp -d data/geosite.XXXXXX)
  trap 'rm -rf -- "$stage"' EXIT
  mkdir "$stage/dlc" "$stage/geosite-raw"
  fetch_list() {
    local raw="$stage/geosite-raw/$1.raw"
    curl -fsSL --retry 3 --proto '=https' --max-time 180 \
      -w '%{url_effective} HTTP %{response_code} bytes=%{size_download} redirects=%{num_redirects} seconds=%{time_total}\n' \
      "https://raw.githubusercontent.com/laincat/Rules/$revision/Surge/$2" -o "$raw"
    python3 scripts/convert_domains.py "$raw" "$stage/dlc/$3"
  }
  fetch_list ai Ruleset/AI.list category-ai
  fetch_list ozon Ruleset/Ozon.list ozon
  fetch_list advertising Advertising/Advertising.Reject.list advertising
  mkdir -p data/dlc data/geosite-raw
  mv -f "$stage/dlc/"* data/dlc/
  mv -f "$stage/geosite-raw/"* data/geosite-raw/
  printf '%s\n' "$revision" > data/rules-revision
  rm -rf -- "$stage"
  trap - EXIT
fi

DLC_REVISION=dd4e3c080cee602512768e8109f89fafaa94b8ca
compiler="$ROOT/data/v2fly-domain-list"
if [[ ! -d $compiler/.git ]]; then
  git init -q "$compiler"
  git -C "$compiler" remote add origin https://github.com/v2fly/domain-list-community.git
fi
if ! git -C "$compiler" cat-file -e "${DLC_REVISION}^{commit}" 2>/dev/null; then
  git -C "$compiler" fetch --no-tags --depth 1 origin "$DLC_REVISION"
fi
if [[ $(git -C "$compiler" rev-parse --verify HEAD 2>/dev/null || true) != "$DLC_REVISION" ]]; then
  git -C "$compiler" -c core.autocrlf=false checkout --detach "$DLC_REVISION"
fi
[[ $(git -C "$compiler" rev-parse HEAD) == "$DLC_REVISION" ]]

# The compiler treats every file in datapath as a list, including the profile.
profile="$ROOT/data/geosite-profile.json"
printf '%s\n' '[{"name":"geosite.dat","mode":"allowlist","lists":["category-ai","ozon","advertising"]}]' > "$profile"
cd "$compiler"
go build -mod=readonly -o "$ROOT/data/dlc-compiler" .
"$ROOT/data/dlc-compiler" -datapath "$ROOT/data/dlc" -outputname geosite.dat \
  -outputdir "$ROOT/output" -datprofile "$profile"
