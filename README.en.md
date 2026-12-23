<div align="center">
  <h1>Barium</h1>
  <p><strong>An open-source macOS proxy client with per-app routing</strong></p>
  <p>
    <a href="docs/en.md"><img src="docs/badges/website.svg" alt="Website · Barium" height="20"></a>
    <a href="https://github.com/AliceWang-human/Barium/releases/latest"><img src="https://img.shields.io/github/v/release/AliceWang-human/Barium?style=flat-square&amp;color=1475DC&amp;label=release" alt="Latest release" height="20"></a>
    <a href="docs/guide.en.md"><img src="docs/badges/platform.svg" alt="Platform · macOS 13+" height="20"></a>
    <a href="https://github.com/SagerNet/sing-box"><img src="docs/badges/core.svg" alt="Core · sing-box" height="20"></a>
    <a href="LICENSE"><img src="docs/badges/license.svg" alt="License · GPL-3.0-or-later" height="20"></a>
  </p>
  <p>
    <a href="README.md">简体中文</a> &nbsp;|&nbsp; <strong>English</strong> &nbsp;|&nbsp; <a href="docs/en.md">Website</a>
  </p>
</div>

## About Barium

**Barium** is a Mac proxy client powered by [sing-box](https://github.com/SagerNet/sing-box). It began as a fork of [HacBox v0.2.9.1](https://github.com/hacrubin/HacBox) and is maintained independently for Macs with Apple silicon running macOS 13 or later.

Import a subscription, switch nodes from the menu bar, and check your exit IP and live traffic on the dashboard. Barium supports System Proxy and per-app routing for TUN traffic. For a local proxy just for Git or a terminal session, use the separate Barium Lab build.

**[Download](https://github.com/AliceWang-human/Barium/releases/latest)** · [v1.0.8 RC1 preview notes](docs/releases/v1.0.8-rc.1.md#english) · [v1.0.7 release notes](docs/releases/v1.0.7.md#english) · [Install](docs/guide.en.md) · [Releases](https://github.com/AliceWang-human/Barium/releases) · [Build from source](desktop/README.en.md)

Starting with [v1.0.4](docs/releases/v1.0.4.md#english), open **Tools → Barium** to read release notes, download updates, and install them when you're ready. If you're on an earlier version, install this release manually once.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-en-dark.png">
  <img src="docs/screenshots/dashboard-en-light.png" width="100%" alt="Classic Cards dashboard with the active node, exit IP and live traffic chart">
</picture>

## Using Barium on your Mac

### Switch nodes from the menu bar

With the main window hidden, you can connect, disconnect, pick a node, or switch between Rule, Global, and Direct. The dashboard offers four layouts in light and dark mode. Choose from Classic Cards, Landmark, Focus Prism, and Minimal List.

### Connect and disconnect

These controls apply to the stable release of **Barium v1.0.7**. Both switches are off while disconnected. The first connection requires administrator approval.

| Use case | How to connect |
| --- | --- |
| Apps that follow macOS proxy settings | Click **Connect** or turn on **System Proxy**. Each manual connection using **Connect** starts with System Proxy alone. |
| Capture TUN traffic as well | Turn on **TUN Mode**. This also enables System Proxy. Turning off TUN leaves System Proxy on. |
| Disconnect | Click **Disconnect** or turn off **System Proxy**. Once disconnected, both switches are off and the local port closes. |
| A terminal or development tool | While connected, copy the HTTP or SOCKS5 address from the menu bar. For a local listener only, use [Barium Lab](desktop/README.en.md). |

The list in **Tools → TUN Per-App** applies only to traffic entering through TUN. Requests sent through System Proxy or a manually configured HTTP or SOCKS5 address follow the current outbound mode and routing rules.

## Nodes and subscriptions

Paste a subscription URL, a node link, Clash YAML, or sing-box JSON. Set a separate refresh interval for each subscription. You can test the latency of every node in a group at once and sort the list by the results.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/proxies-en-dark.png">
  <img src="docs/screenshots/proxies-en-light.png" width="100%" alt="Proxies grouped by subscription with protocol and latency for each node">
</picture>

- **Node mode** uses one node for proxied traffic. Supported protocols include VLESS, VMess, Shadowsocks, Trojan, Hysteria 2, TUIC, and WireGuard.
- **Policy groups** let you choose a node manually, run automatic latency tests, or use a fallback. You can send traffic to different groups with routing rules.

## Connections and settings

- **Connections** lets you inspect destinations, traffic, and matched rules. Filter by proxy or direct, close a single connection, or add an identified process to your TUN list.
- **Developer Tools** lets you configure Git, npm / pnpm, pip, and Cargo individually. If another program edits a configuration file, Barium stops writing to it to preserve your changes.
- **Backups and sync** let you export an encrypted backup and preview its contents before restoring. You can also sync subscriptions, nodes, and routing rules through your own WebDAV server.

Bring your own nodes or subscription. The screenshots use sample nodes, addresses, and traffic.

## License and credits

Original work © 2026 hacrubin · Modifications © 2026 Barium contributors

[GPL-3.0-or-later](LICENSE) · [Copyright and changes](COPYRIGHT.md) · [Original notice](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.txt)
