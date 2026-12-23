<div align="center">
  <h1>Barium</h1>
  <p><strong>支持按应用分流的开源 macOS 代理客户端</strong></p>
  <p>
    <a href="docs/index.md"><img src="docs/badges/website.svg" alt="Website · Barium" height="20"></a>
    <a href="https://github.com/AliceWang-human/Barium/releases/latest"><img src="https://img.shields.io/github/v/release/AliceWang-human/Barium?style=flat-square&amp;color=1475DC&amp;label=release" alt="最新稳定版" height="20"></a>
    <a href="docs/guide.md"><img src="docs/badges/platform.svg" alt="Platform · macOS 13+" height="20"></a>
    <a href="https://github.com/SagerNet/sing-box"><img src="docs/badges/core.svg" alt="Core · sing-box" height="20"></a>
    <a href="LICENSE"><img src="docs/badges/license.svg" alt="License · GPL-3.0-or-later" height="20"></a>
  </p>
  <p>
    <strong>简体中文</strong> &nbsp;|&nbsp; <a href="README.en.md">English</a> &nbsp;|&nbsp; <a href="docs/index.md">项目主页</a>
  </p>
</div>

## 项目介绍

**Barium** 是 [HacBox v0.2.9.1](https://github.com/hacrubin/HacBox) 的独立 macOS 分支，使用 [sing-box](https://github.com/SagerNet/sing-box) 管理代理连接和路由。当前版本适用于搭载 Apple 芯片、运行 macOS 13 或更高版本的 Mac。

导入订阅后，你可以在菜单栏切换节点，在仪表盘查看出口 IP 和实时速率。Barium 支持系统代理和 TUN 分应用。如果只想给终端或 Git 提供本地代理，可以使用独立的 Barium Lab。

**[下载 Mac 版](https://github.com/AliceWang-human/Barium/releases/latest)** · [v1.0.8 RC1 候选版说明](docs/releases/v1.0.8-rc.1.md) · [v1.0.7 更新日志](docs/releases/v1.0.7.md) · [安装指南](docs/guide.md) · [版本记录](https://github.com/AliceWang-human/Barium/releases) · [源码构建](desktop/README.md)

从 [v1.0.4](docs/releases/v1.0.4.md) 起，在「工具 → Barium」里就能阅读更新日志、下载新版并确认安装。使用更早版本的用户需要先手动安装一次。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.png">
  <img src="docs/screenshots/dashboard-light.png" width="100%" alt="经典卡片仪表盘显示当前节点、出口 IP、出站模式与实时流量">
</picture>

## 在 Mac 上使用 Barium

### 从菜单栏换节点

主窗口收起后，仍能在菜单栏连接、断开、选择节点，或在「规则」「全局」「直连」之间切换。仪表盘提供经典卡片、地标全景、沉浸聚光和极简列表四种布局，浅色和深色外观都可用。

### 连接与断开

以下操作适用于 **Barium v1.0.7 正式版**。未连接时，系统代理和 TUN 两个开关都关闭。首次接管网络需要管理员授权。

| 使用场景 | 接入方式 |
| --- | --- |
| 让遵循 macOS 代理设置的应用使用 Barium | 点击「连接」或打开「系统代理」。每次手动点击「连接」都从系统代理开始。 |
| 同时接收 TUN 流量 | 开启「TUN 模式」，系统代理也会开启。关闭 TUN 后，系统代理保持开启。 |
| 断开连接 | 点击「断开」或关闭「系统代理」。断开成功后，两个开关都关闭，本地端口停止监听。 |
| 给终端或开发工具指定代理 | 连接后从菜单栏复制 HTTP 或 SOCKS5 地址。只需本地端口时，请使用 [Barium Lab](desktop/README.md)。 |

「工具 → TUN 分应用」的名单只作用于通过 TUN 进入的流量。应用通过系统代理或手动指定的 HTTP / SOCKS5 地址发出的请求，仍按当前出站模式和路由规则处理。

## 节点与订阅

粘贴订阅链接、单个节点链接、Clash YAML 或 sing-box JSON 即可导入。每个订阅都能单独设置更新间隔。节点按订阅分组，可以批量测试延迟，再按结果排序。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/proxies-dark.png">
  <img src="docs/screenshots/proxies-light.png" width="100%" alt="按订阅分组的节点列表，展示节点协议、地址和延迟">
</picture>

- **节点模式**　选一个节点作为代理出口。支持 VLESS、VMess、Shadowsocks、Trojan、Hysteria 2、TUIC、WireGuard 等协议。
- **策略组模式**　将多个节点编成一组，按需手动选择、自动测速或故障转移。不同的路由规则可以指向不同的组。

## 连接排查与配置管理

- **活跃连接**　按代理或直连筛选，查看目标地址、命中规则和流量。发现异常时可以单独断开一条连接。识别到进程路径后，还能将它加入 TUN 分应用名单。
- **开发工具**　分别管理 Git、npm / pnpm、pip 和 Cargo 的代理配置。检测到配置被其他程序修改后，Barium 会停止写入，保留你的改动。
- **备份与同步**　导出加密备份，恢复前可预览内容。也可以通过自己的 WebDAV 服务同步订阅、节点和分流规则。

Barium 不提供节点或订阅。截图中的节点、地址和流量均为演示数据。

## 开源与许可

原作 © 2026 hacrubin · Barium 修改部分 © 2026 Barium contributors

[GPL-3.0-or-later](LICENSE) · [版权与修改声明](COPYRIGHT.md) · [原始声明](NOTICE) · [第三方许可](THIRD_PARTY_NOTICES.txt)
