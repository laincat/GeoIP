# Sources and matching rules

[中文](README.md) · [Downloads](../../README.en.md) · [Build](../build/README.en.md)

## Country.mmdb and geoip.dat

[config.json](../../config.json) combines [IPinfo](https://ipinfo.io/data) country intervals, the IPv4 and IPv6 [iptoasn.com](https://iptoasn.com/) dumps, public lists and reserved ranges. The `country.csv.gz` download requires `IPINFO_TOKEN`. See `wantedList` for each service's ASNs.

| Label | Source |
|---|---|
| Two-letter country and region codes | IPinfo `start_ip` through `end_ip`, inclusive |
| CN | Country records plus `china.txt` and `china6.txt` from [china-operator-ip](https://github.com/gaoyifan/china-operator-ip) |
| CLOUDFLARE | [Cloudflare](https://www.cloudflare.com/ips/) IPv4 and IPv6 plus ASNs |
| CLOUDFRONT | Both families in [AWS](https://ip-ranges.amazonaws.com/ip-ranges.json) with `service == CLOUDFRONT` |
| FACEBOOK, NETFLIX, TWITTER | Configured ASNs |
| FASTLY | Both [Fastly](https://api.fastly.com/public-ip-list) address lists plus ASNs |
| GOOGLE | [goog.json](https://www.gstatic.com/ipranges/goog.json), [cloud.json](https://www.gstatic.com/ipranges/cloud.json) and ASNs |
| TELEGRAM | [Telegram CIDRs](https://core.telegram.org/resources/cidr.txt) and ASNs |
| TOR | [Tor exit list](https://check.torproject.org/torbulkexitlist) |
| PRIVATE | [Private, loopback, multicast and reserved ranges](../../plugin/special/private.go) |

An IP can belong to several lists in `geoip.dat`. `Country.mmdb` returns one `country.iso_code`. Ordinary country codes are written first in name order. Later entries take precedence in the default override order.

```text
CN < CLOUDFLARE < CLOUDFRONT < FACEBOOK < FASTLY < GOOGLE < NETFLIX < TELEGRAM < TWITTER < TOR < PRIVATE
```

Custom MMDB output removes `excludedList` first. If any names remain in `wantedList`, only those names are written in the specified order. Otherwise `overwriteList` applies.

## GeoLite2-ASN.mmdb

[config-asn.json](../../config-asn.json) keeps `ASxxxx` entries out of the country database. It reads the same two iptoasn dumps and skips unassigned ASN 0. `autonomous_system_number` is an unsigned 32-bit number. `autonomous_system_organization` uses the first organization for the ASN, reading IPv4 first. The database type is `GeoLite2-ASN`.

## geosite.dat

The [build script](../../scripts/build-geosite.sh) resolves [Rules](https://github.com/laincat/Rules) `main` or `RULES_BRANCH` once. All three files use that commit. Bare domains become exact `full:` rules. Leading dots produce `domain:` rules covering the domain and its subdomains. The compiler drops redundant children.

| Category | Rules path |
|---|---|
| `category-ai` | `Surge/Ruleset/AI.list` |
| `ozon` | `Surge/Ruleset/Ozon.list` |
| `advertising` | `Surge/Advertising/Advertising.Reject.list` |
