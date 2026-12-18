# Build and verify

[中文](README.md) · [Downloads](../../README.en.md) · [Sources](../data/README.en.md)

## Local build

Run from the repository root with Git, Bash, curl, gzip, sha256sum, the Go version in [go.mod](../../go.mod) and Python 3.13. Set `IPINFO_TOKEN` through a secure environment. Keep it out of shell history, configuration and logs.

```bash
python3 -m pip install -r requirements-ci.txt
bash scripts/fetch-data.sh --force
bash scripts/build-verified.sh
```

Without `--force`, the downloader reuses files that pass size and gzip checks. A failed download preserves the previous copy. The build freezes service inputs in `config.snapshot.json`, builds all four products twice and compares hashes. It checks both MMDB structures, country coverage and precedence, ASN boundaries and organizations, DAT ranges and domain matching. `output/` contains the four binaries, both checksum files, `inputs.json`, `version` and `snapshot-manifest.json`.

## Individual commands and reproducibility

```bash
export SOURCE_DATE_EPOCH=$(git log -1 --pretty=%ct)
go build -o ./geoip ./cmd/geoip
python3 scripts/source_snapshot.py snapshot
./geoip convert -c config.snapshot.json
./geoip convert -c config-asn.json
bash scripts/build-geosite.sh
```

`./geoip convert -c config.json` reads live service lists. Compare builds with identical frozen inputs and `SOURCE_DATE_EPOCH`. When unset, the CLI uses the current time for MMDB metadata. `inputs.json` contains hashes and revisions. To reproduce a past build, also retain the inputs if their terms permit it. Run `bash scripts/build-geosite.sh --reuse-inputs` to reuse the domain lists. The compiler is pinned to [v2fly dd4e3c0](https://github.com/v2fly/domain-list-community/tree/dd4e3c080cee602512768e8109f89fafaa94b8ca).

## Commands and tests

[cmd/geoip](../../cmd/geoip) provides `convert`, `lookup`, `merge` and `list`. [lib](../../lib) handles configuration, IP sets and downloads. Run `./geoip list` to see the formats registered in [plugin](../../plugin). `Container.Loop` returns a synchronous snapshot so you can remove entries during iteration. Concurrent writes to the same container are unsafe.

```bash
go mod verify
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
python3 -m unittest discover -s .github/scripts
python3 scripts/verify_dependency_build.py ./geoip
```

Regenerate protobuf bindings with `protoc --go_out=. --go_opt=paths=source_relative plugin/v2ray/geoip.proto`.

## Automation

- [Dependency validation](../../.github/workflows/dependency-validation.yml) uses local fixtures on pull requests. For live validation the repository owner selects a reviewed branch and enters its full SHA as `live_sha` in a manual run. A matching SHA enables `live`. It downloads fresh data, verifies the four products and compares them with `main`. It has read-only access and uploads nothing. Check the `live` conclusion. A skipped job provides no live evidence.
- [build.yml](../../.github/workflows/build.yml) **publishes** on upstream events, relevant pushes to `main`, manual runs and an hourly fallback at minute 7 UTC. The build has read access. Only the publish job has write access. A complete matching release skips product updates. The timestamp alone does not trigger an update.
- GitHub uses the `geoip` tag and uploads the manifest last. The `release` branch keeps one snapshot for jsDelivr. [CNB sync](../../.github/workflows/sync-cnb.yml) mirrors `main` with a lease, downloads assets by immutable GitHub ID and checks the manifest before and after transfer. It updates changed files and reads every public asset back. The CNB API token goes only to `https://api.cnb.cool`.
- [Dependabot](../../.github/dependabot.yml) checks Go, pip and Actions daily at 09:00 Beijing time. [Validated merge](../../.github/workflows/dependabot-auto-merge.yml) handles eligible signed Dependabot patch and minor changes after the current commit passes. Major and unclassified changes require manual review. Actions use full commit SHAs.
