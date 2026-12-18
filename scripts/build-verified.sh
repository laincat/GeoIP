#!/usr/bin/env bash
# Run the same checks locally, in read-only validation and before publication.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-$(git log -1 --pretty=%ct)}"
products=(Country.mmdb geoip.dat GeoLite2-ASN.mmdb geosite.dat)
checksums=$(mktemp)
trap 'rm -f -- "$checksums"' EXIT

python3 scripts/source_snapshot.py snapshot
go build -o ./geoip ./cmd/geoip
build() {
  ./geoip convert -c config.snapshot.json
  ./geoip convert -c config-asn.json
  bash scripts/build-geosite.sh "$@"
}

build
(cd output && sha256sum "${products[@]}") > "$checksums"
build --reuse-inputs
(cd output && sha256sum -c "$checksums")
go tool mmdbverify -file output/Country.mmdb
go tool mmdbverify -file output/GeoLite2-ASN.mmdb
python3 scripts/verify_mmdb.py output/Country.mmdb
python3 scripts/verify_mmdb_vs_source.py output/Country.mmdb --config config.snapshot.json --products
python3 scripts/source_snapshot.py manifest
cp "$checksums" output/artifacts.sha256sum
head -n 1 "$checksums" > output/Country.mmdb.sha256sum
date -u +%Y%m%d%H%M > output/version
python3 tools/release_snapshot.py build output --source "${GITHUB_SHA:-$(git rev-parse HEAD)}"
