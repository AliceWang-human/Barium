<div align="center">
  <img src="desktop/src/renderer/src/assets/barium.png" width="96" alt="Barium">
  <h1>Barium</h1>
  <p>为 macOS 设计的网络代理客户端</p>
  <p><a href="https://github.com/AliceWang-human/Barium/releases/latest"><strong>下载最新稳定版</strong></a> · <a href="https://github.com/AliceWang-human/Barium/releases/tag/v1.0.0">首个版本 v1.0.0</a> · <a href="desktop/README.md">从源码构建</a> · <a href="COPYRIGHT.md">版权声明</a></p>
</div>

**Barium 是基于 [HacBox](https://github.com/hacrubin/HacBox) 的独立修改版。** 原作 © 2026 hacrubin，修改部分 © 2026 Barium contributors。项目独立维护，与上游无隶属或背书关系。

## 选择连接方式

| 方式 | 适用场景 |
| --- | --- |
| 仅本地端口 | 保留现有网络设置。只让明确配置了本地 HTTP 或 SOCKS5 代理的应用使用 Barium。 |
| 系统代理 | 通过 macOS 系统代理设置转发支持该设置的应用流量。 |
| TUN | 通过虚拟网络接口按规则处理流量，支持按应用配置路由。 |

连接按钮控制本地内核，系统代理和 TUN 各有开关。其他客户端正在管理网络时，请保留现有连接并关闭 Barium 的这两个开关。首次使用需要系统权限的功能时，macOS 可能要求授权。

## 安装与更新

首版提供适用于 **Apple 芯片、macOS 13 或更高版本**的磁盘映像。请从本仓库的 [Releases](https://github.com/AliceWang-human/Barium/releases) 下载同一版本的 DMG 与 SHA256SUMS.txt，在下载目录运行以下命令核对文件。

```sh
shasum -a 256 -c SHA256SUMS.txt
```

校验通过后打开磁盘映像，将 Barium 拖到“应用程序”。首版使用本地临时签名，未经 Apple 公证。macOS 可能阻止打开，遇到来源警告时请先确认来源或自行构建，无需关闭系统安全保护。

正式版默认自动检查本仓库的稳定版本。可在「工具 → 设置 → 自动检查更新」关闭，或在「工具 → Barium」手动检查。发现更新后可自行前往发布页下载，应用不会自动替换已安装版本。后续源码与安装包均在本仓库发布。

## 数据与使用说明

- 本软件不提供节点、订阅或网络接入服务。请自行确认服务商和配置来源可信，并遵守所在地法律及网络使用规定。
- 节点与订阅可能包含访问凭据，请勿公开配置、备份或完整日志。启用云同步时，请确认目标存储由你控制。
- 更新检查向 GitHub 请求公开版本信息，不附带节点、订阅或本地配置。出口地址查询、订阅刷新和连通性测试会访问对应服务。
- 首次启动时会显示免责声明，在设置中可以再次查看。系统代理和 TUN 可能影响其他应用的网络连接。

## 版权与许可

本项目采用 [GNU GPL 第 3 版或后续版本](LICENSE)。原始 [NOTICE](NOTICE) 及[修改声明](COPYRIGHT.md)随源码与安装包一并提供。各组件的版权和许可见[第三方声明](THIRD_PARTY_NOTICES.txt)。

软件按现状提供。在法律允许的范围内，作者和贡献者不保证服务连续可用，也不对使用所致损失承担责任。本声明不影响适用法律及软件许可赋予你的权利。
