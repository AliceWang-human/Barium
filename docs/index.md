<div align="center">
  <img src="../desktop/src/renderer/src/assets/barium.png" width="80" alt="Barium">
  <h1>Barium for Mac</h1>
  <p><strong>简体中文</strong> &nbsp;|&nbsp; <a href="en.md">English</a></p>
  <p><a href="https://github.com/AliceWang-human/Barium/releases/latest"><strong>下载稳定版</strong></a> · <a href="guide.md">安装与使用</a> · <a href="../README.md">项目仓库</a></p>
</div>

## 关于项目

Barium 是 [HacBox v0.2.9.1](https://github.com/hacrubin/HacBox) 的独立 macOS 分支。桌面界面使用 Electron 和 React，代理内核基于 sing-box。项目保留了上游的订阅、节点和路由管理，针对 Mac 重新设计了菜单栏、应用分流和系统代理的接管与恢复流程。

举个例子。你正在用另一个代理客户端开视频会议，同时想试一个新节点。这时可以让 Barium 只监听本地端口，把测试工具单独指向它。会议软件继续使用原有的网络设置。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="screenshots/dashboard-dark.png">
  <img src="screenshots/dashboard-light.png" width="100%" alt="Barium 仪表盘，展示系统代理接入、规则分流和当前节点">
</picture>

## 三个经常用到的设置

### 用分应用名单控制浏览器和会议软件

在「工具 → TUN 分应用」中选择「仅代理已选」，勾选浏览器。也可以选择「绕过已选」，让会议软件绕过 Barium。名单在启用 TUN 和分应用功能后生效。对进入 Barium 的流量，还可以按域名或 IP 设定路由规则。

### 在活跃连接里找到真正联网的进程

有些应用把下载交给独立的辅助进程。打开「工具 → 活跃连接」，查看目标地址和实际命中的规则。Barium 能识别进程路径时，可以直接把这个进程加入分应用名单。

### 临时给终端用，或长期给开发工具用

只用一次，可以从菜单栏复制 HTTP 或 SOCKS5 地址，填入当前工具。经常使用时，可以在「工具 → 开发工具」关联 Git、npm / pnpm、pip 或 Cargo。关联会写入工具的用户配置，退出 Barium 后仍保留。停用前请先解除关联。

## 版本与数据

- **Barium** 是面向日常使用的正式版。支持系统代理、TUN 和本地端口。默认检查稳定版更新，你可以在「工具 → Barium」查看[更新日志](releases/v1.0.4.md)、下载并安装新版。
- **Barium Lab** 是开发者使用的隔离构建，数据目录独立，仅支持本地端口，不包含特权网络辅助服务。可按[构建说明](../desktop/README.md)自行编译。
- **备份与迁移**　换机前可以导出加密备份，也可以通过自己的 WebDAV 服务同步。请妥善保管配置文件、备份和同步口令。

Barium 不提供节点或订阅。界面截图使用演示数据。

[版本记录](https://github.com/AliceWang-human/Barium/releases) · [版权与修改声明](../COPYRIGHT.md) · [开源许可](../LICENSE)
