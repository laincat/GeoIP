# GeoIP

[English](README.en.md) · [数据和优先级](docs/data/README.md) · [构建与验证](docs/build/README.md)

为 mihomo 提供四份 IP 和域名数据。点击文件名下载 GitHub Release 的最新版本。其他客户端请按支持的格式选用。

## 四个产物

| 文件 | mihomo 字段 | 内容 | CNB 镜像 |
|---|---|---|---|
| [Country.mmdb](https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb) | `mmdb` | 国家码、服务类别和保留地址，可用于 Surge GEOIP | [下载](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/Country.mmdb) |
| [geoip.dat](https://github.com/laincat/GeoIP/releases/latest/download/geoip.dat) | `geoip` | 同源的 V2Ray IP 列表，保留重叠标签 | [下载](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/geoip.dat) |
| [GeoLite2-ASN.mmdb](https://github.com/laincat/GeoIP/releases/latest/download/GeoLite2-ASN.mmdb) | `asn` | ASN 号和组织名 | [下载](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/GeoLite2-ASN.mmdb) |
| [geosite.dat](https://github.com/laincat/GeoIP/releases/latest/download/geosite.dat) | `geosite` | AI、Ozon、广告与追踪域名 | [下载](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/geosite.dat) |

## 订阅地址

```yaml
geodata-mode: true
geo-auto-update: true
geox-url:
  mmdb: "https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb"
  geoip: "https://github.com/laincat/GeoIP/releases/latest/download/geoip.dat"
  asn: "https://github.com/laincat/GeoIP/releases/latest/download/GeoLite2-ASN.mmdb"
  geosite: "https://github.com/laincat/GeoIP/releases/latest/download/geosite.dat"
```

GitHub 在固定标签 `geoip` 下滚动更新。[校验和](https://github.com/laincat/GeoIP/releases/latest/download/artifacts.sha256sum)覆盖四个文件，另有 [Country 单独校验和](https://github.com/laincat/GeoIP/releases/latest/download/Country.mmdb.sha256sum)、[输入摘要](https://github.com/laincat/GeoIP/releases/latest/download/inputs.json)和 [UTC 版本](https://github.com/laincat/GeoIP/releases/latest/download/version)。

CNB 同步有延迟。混用镜像前对比 [GitHub 清单](https://github.com/laincat/GeoIP/releases/latest/download/snapshot-manifest.json)和 [CNB 清单](https://cnb.cool/laincat/GeoIP/-/releases/download/geoip/snapshot-manifest.json)的源提交与文件摘要。[jsDelivr 备用地址](https://cdn.jsdelivr.net/gh/laincat/GeoIP@release/Country.mmdb)有大小和缓存限制。

## 使用和维护

<a id="每个产物里的条目"></a><a id="countrymmdb--geoipdat"></a><a id="geolite2-asnmmdb"></a><a id="geositedat"></a><a id="数据来源"></a>

- [标签、数据来源和覆盖顺序](docs/data/README.md)

<a id="本地构建"></a><a id="可复现构建"></a><a id="构建流程"></a><a id="项目结构"></a>

- [本地构建四份产物与复现步骤](docs/build/README.md)

<a id="自动化"></a><a id="依赖维护"></a><a id="构建与验证安全2026-10"></a>

- [只读验收、发布、镜像与依赖更新](docs/build/README.md#自动化)

## 与上游的关系

代码基于 [Loyalsoldier/geoip](https://github.com/Loyalsoldier/geoip)，使用 IPinfo、iptoasn.com、公开 IP 列表和 [laincat/Rules](https://github.com/laincat/Rules)。

## 许可

[代码 GPL-3.0](LICENSE-GPL) · [数据 CC BY-SA 4.0](LICENSE)
