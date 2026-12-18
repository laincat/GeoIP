# GeoIP

[中文](README.md) · [Sources and precedence](docs/data/README.en.md) · [Build and verify](docs/build/README.en.md)

Use the four files below for mihomo. Check which formats your client supports before using them elsewhere.

| GitHub Release | mihomo field | Contents | CNB mirror |
|---|---|---|---|
| [Country.mmdb](https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb) | `mmdb` | Country, service or reserved range, also for Surge GEOIP | [Download](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/Country.mmdb) |
| [geoip.dat](https://github.com/laincat/GeoIP/releases/latest/download/geoip.dat) | `geoip` | V2Ray IP lists with overlapping labels | [Download](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/geoip.dat) |
| [GeoLite2-ASN.mmdb](https://github.com/laincat/GeoIP/releases/latest/download/GeoLite2-ASN.mmdb) | `asn` | ASN and organization | [Download](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/GeoLite2-ASN.mmdb) |
| [geosite.dat](https://github.com/laincat/GeoIP/releases/latest/download/geosite.dat) | `geosite` | AI, Ozon, ads and tracking domains | [Download](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/geosite.dat) |

## Configure mihomo

```yaml
geodata-mode: true
geo-auto-update: true
geox-url:
  mmdb: "https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb"
  geoip: "https://github.com/laincat/GeoIP/releases/latest/download/geoip.dat"
  asn: "https://github.com/laincat/GeoIP/releases/latest/download/GeoLite2-ASN.mmdb"
  geosite: "https://github.com/laincat/GeoIP/releases/latest/download/geosite.dat"
```

The rolling `geoip` release includes [SHA-256 checksums](https://github.com/laincat/GeoIP/releases/latest/download/artifacts.sha256sum), a [Country checksum](https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb.sha256sum), [input hashes](https://github.com/laincat/GeoIP/releases/latest/download/inputs.json) and a [UTC version](https://github.com/laincat/GeoIP/releases/latest/download/version). CNB may lag. Compare source commits and hashes in the [GitHub manifest](https://github.com/laincat/GeoIP/releases/latest/download/snapshot-manifest.json) and [CNB manifest](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/snapshot-manifest.json) before mixing files. The [jsDelivr fallback](https://cdn.jsdelivr.net/gh/laincat/GeoIP@release/Country.mmdb) has cache and file size limits.

## Origins and licenses

Based on [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip). See [GPL-3.0 for code](LICENSE-GPL) and [CC BY-SA 4.0 for data](LICENSE).
