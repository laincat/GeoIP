# 数据来源与匹配规则

[English](README.en.md) · [下载](../../README.md) · [构建](../build/README.md)

## Country.mmdb 和 geoip.dat

[config.json](../../config.json) 将 [IPinfo](https://ipinfo.io/data) 的 `country.csv.gz`、[iptoasn.com](https://iptoasn.com/) 的 IPv4 与 IPv6 转储、公开网段和内置保留网段合成标签。下载国家库需要 `IPINFO_TOKEN`。服务标签中的 ASN 列表见 `wantedList`。

| 标签 | 来源 |
|---|---|
| 两字母国家或地区码 | IPinfo 的 `start_ip` 到 `end_ip`，含两端 |
| CN | 国家码与 [china-operator-ip](https://github.com/gaoyifan/china-operator-ip) 的 `china.txt`、`china6.txt` 并集 |
| CLOUDFLARE | [Cloudflare](https://www.cloudflare.com/ips/) 的 IPv4、IPv6 和 ASN |
| CLOUDFRONT | [AWS](https://ip-ranges.amazonaws.com/ip-ranges.json) 中 `service == CLOUDFRONT` 的两个地址族 |
| FACEBOOK、NETFLIX、TWITTER | 配置中对应的 ASN |
| FASTLY | [Fastly](https://api.fastly.com/public-ip-list) 的两个地址族和 ASN |
| GOOGLE | [goog.json](https://www.gstatic.com/ipranges/goog.json)、[cloud.json](https://www.gstatic.com/ipranges/cloud.json) 和 ASN |
| TELEGRAM | [Telegram CIDR](https://core.telegram.org/resources/cidr.txt) 和 ASN |
| TOR | [Tor 出口列表](https://check.torproject.org/torbulkexitlist) |
| PRIVATE | [内置私有、回环、组播和保留网段](../../plugin/special/private.go) |

`geoip.dat` 可让一个 IP 同时匹配多个标签。`Country.mmdb` 只返回一个 `country.iso_code`。默认先按名称写入普通国家码，再按以下顺序覆盖，右侧优先。

```text
CN < CLOUDFLARE < CLOUDFRONT < FACEBOOK < FASTLY < GOOGLE < NETFLIX < TELEGRAM < TWITTER < TOR < PRIVATE
```

自定义 MMDB 输出时，先排除 `excludedList`。若 `wantedList` 仍有有效名称，就只写这些名称并按指定顺序覆盖，否则按 `overwriteList` 处理。

## GeoLite2-ASN.mmdb

[config-asn.json](../../config-asn.json) 使用独立容器，避免将 `ASxxxx` 写入国家库。输入与服务分类共用两份 iptoasn 转储。跳过未分配的 ASN 0。`autonomous_system_number` 是无符号 32 位数字，`autonomous_system_organization` 采用该 ASN 首次出现的组织名，IPv4 先读。数据库类型为 `GeoLite2-ASN`，数据来自 iptoasn.com。

## geosite.dat

[构建脚本](../../scripts/build-geosite.sh) 只解析一次 [Rules](https://github.com/laincat/Rules) 的 `main`，也可以用 `RULES_BRANCH` 指定分支。三个文件来自同一次提交。裸域名转成 `full:`，仅匹配自身。带前导点的域名转成 `domain:`，同时匹配子域名。编译器会去掉已被父域覆盖的子项。

| 分类 | Rules 路径 |
|---|---|
| `category-ai` | `Surge/Ruleset/AI.list` |
| `ozon` | `Surge/Ruleset/Ozon.list` |
| `advertising` | `Surge/Advertising/Advertising.Reject.list` |
