#!/usr/bin/env bash
# Fetch into a sibling temporary file. Keep the last good input on any error.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
force=${1:-}
: "${IPINFO_TOKEN:?IPINFO_TOKEN is required to download IPinfo country data}"
token=$IPINFO_TOKEN
unset IPINFO_TOKEN
trap 'if [[ -n ${tmp:-} ]]; then rm -f -- "$tmp"; fi' EXIT

valid_gzip() {
  [[ -f $1 ]] && [[ $(wc -c < "$1") -ge $2 ]] && gzip -t "$1" 2>/dev/null
}

fetch() {
  local url=$1 out=$2 minimum=$3 stats status redirects seconds final
  shift 3
  if [[ $force != --force ]] && valid_gzip "$out" "$minimum"; then
    echo "Reusing verified $out"
    return
  fi
  tmp=$(mktemp "${out}.XXXXXX")
  # The signed URL and any error body must stay out of logs and process arguments.
  if ! stats=$(curl -q -fsL --proto '=https' --retry 3 --retry-delay 5 --max-time 300 \
      -w '%{response_code} %{num_redirects} %{time_total} %{url_effective}' \
      "$@" "$url" -o "$tmp"); then
    echo "Download failed for $out (HTTP ${stats%% *})" >&2
    return 1
  fi
  read -r status redirects seconds final <<< "$stats"
  final=${final%%\?*}
  final=${final#https://}
  final=${final%%/*}
  echo "$url HTTP $status redirects=$redirects final_host=${final##*@} seconds=$seconds"
  if [[ $status != 200 ]] || ! valid_gzip "$tmp" "$minimum"; then
    echo "Invalid response or gzip for $out" >&2
    return 1
  fi
  mv -f -- "$tmp" "$out"
  tmp=
  echo "$out bytes=$(wc -c < "$out")"
}

mkdir -p data/ipinfo data/iptoasn
fetch https://ipinfo.io/data/free/country.csv.gz data/ipinfo/country.csv.gz 100000 \
  --get --data-urlencode 'token@-' < <(printf '%s' "$token")
unset token
for name in ip2asn-v4.tsv.gz ip2asn-v6.tsv.gz; do
  fetch "https://iptoasn.com/data/$name" "data/iptoasn/$name" 1
done
