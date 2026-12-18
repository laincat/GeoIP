# 构建与验证

[English](README.en.md) · [下载](../../README.md) · [数据来源](../data/README.md)

## 本地构建

从仓库根目录运行。需要 Git、Bash、curl、gzip、sha256sum、[go.mod](../../go.mod) 指定的 Go 和 Python 3.13。通过本机安全环境注入 `IPINFO_TOKEN`。避免在命令历史、配置文件或日志中写入令牌。

```bash
python3 -m pip install -r requirements-ci.txt
bash scripts/fetch-data.sh --force
bash scripts/build-verified.sh
```

`fetch-data.sh` 不带 `--force` 时复用通过大小和 gzip 校验的文件。下载失败时保留该文件的旧版本。`build-verified.sh` 将服务列表冻结为 `config.snapshot.json`。脚本为四个产物各构建两次，检查 SHA-256、两份 MMDB 的结构、国家覆盖与优先级、ASN 边界与组织名、DAT 网络和域名匹配语义。校验通过后，`output/` 中有四份数据、两份校验和、`inputs.json`、`version` 和 `snapshot-manifest.json`。

## 单独构建和复现

```bash
export SOURCE_DATE_EPOCH=$(git log -1 --pretty=%ct)
go build -o ./geoip ./cmd/geoip
python3 scripts/source_snapshot.py snapshot
./geoip convert -c config.snapshot.json
./geoip convert -c config-asn.json
bash scripts/build-geosite.sh
```

`./geoip convert -c config.json` 直接读取远端服务列表。比较两个版本时应使用同一份冻结输入和同一个 `SOURCE_DATE_EPOCH`。单独运行 CLI 且未设置该变量时，MMDB 写入当前时间。`inputs.json` 只记录摘要与版本。若许可允许，需要另外保存对应输入才能复现。只重建域名库时可用 `bash scripts/build-geosite.sh --reuse-inputs`。编译器固定为 [v2fly dd4e3c0](https://github.com/v2fly/domain-list-community/tree/dd4e3c080cee602512768e8109f89fafaa94b8ca)。

## 项目结构与回归

[cmd/geoip](../../cmd/geoip) 提供 `convert`、`lookup`、`merge` 和 `list`。[lib](../../lib) 管理配置、IP 集合和取数。[plugin](../../plugin) 注册输入和输出。用 `./geoip list` 查看支持的格式。`Container.Loop` 返回同步快照，允许在遍历时移除条目。不要同时写入同一个容器。

```bash
go mod verify
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py'
python3 -m unittest discover -s .github/scripts
python3 scripts/verify_dependency_build.py ./geoip
```

更改 protobuf 后运行 `protoc --go_out=. --go_opt=paths=source_relative plugin/v2ray/geoip.proto`。

## 自动化

- [Dependency validation](../../.github/workflows/dependency-validation.yml) 的普通 PR 校验只使用本地样例。仓库所有者可手动选择已审查的分支，在 `live_sha` 中输入该分支的完整提交 SHA。仅 SHA 匹配时才运行 `live`。此任务强制重新下载、校验四份产物并与 `main` 对比。它只读仓库，既不上传文件也不发布。请核对 `live` 的结论，跳过表示本次没有实测。
- [build.yml](../../.github/workflows/build.yml) 由上游事件、相关 `main` 提交、手动派发和每小时 UTC 第 7 分钟的兜底计划触发。此入口**会发布**。构建只读，发布任务有写权限。已有清单、附件和内容都通过核对时跳过产物更新。版本时间变化不单独触发更新。
- GitHub 固定标签 `geoip`，最后上传快照清单。`release` 只保留单次产物提交，供 jsDelivr 读取。[CNB 同步](../../.github/workflows/sync-cnb.yml) 从 `main` 更新源码，用租约防止覆盖并发提交。附件按 GitHub asset ID 拉取，下载前后校验清单，按需上传并逐份回读。CNB API 令牌仅发往 `https://api.cnb.cool`。
- [Dependabot](../../.github/dependabot.yml) 每天北京时间 09:00 检查 Go、pip 和 Actions。仅签名和元数据符合条件且当前提交通过验证的 Dependabot 补丁和次版本 PR 由 [validated merge](../../.github/workflows/dependabot-auto-merge.yml) 自动合并。主版本和无法判断的更新留给人工。Action 固定到完整提交 SHA。
