<div align="center">
  <img src="../desktop/src/renderer/src/assets/barium.png" width="80" alt="Barium">
  <h1>Barium for Mac</h1>
  <p><a href="index.md">简体中文</a> &nbsp;|&nbsp; <strong>English</strong></p>
  <p><a href="https://github.com/AliceWang-human/Barium/releases/latest"><strong>Download for Mac</strong></a> · <a href="guide.en.md">User guide</a> · <a href="../README.en.md">Repository</a></p>
</div>

## About the project

Barium is an independently maintained macOS fork of [HacBox v0.2.9.1](https://github.com/hacrubin/HacBox). It pairs an Electron and React desktop app with the sing-box core. Barium keeps the upstream subscription, node, and routing tools and adapts the menu bar, per-app routing, and system proxy management for Mac.

Suppose you’re on a video call using another proxy client and want to try a new node. Run Barium in local port mode and point just your test tool at that port. Your calling app can keep its existing network settings.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="screenshots/dashboard-en-dark.png">
  <img src="screenshots/dashboard-en-light.png" width="100%" alt="Barium dashboard showing System Proxy, rule-based routing, and the current node">
</picture>

## Three ways to use Barium

### Route your browser and video calls separately

Open **Tools → TUN Per-App**. You can include just your browser or exclude your calling app. The list takes effect when TUN and per-app routing are enabled. For traffic that reaches Barium, you can add routing rules for domains or IP addresses.

### Find the process behind a connection

Some apps delegate downloads to a separate helper. Open **Tools → Connections** to see the destination and the rule that matched. When Barium identifies the process path, you can add that process to the per-app list directly.

### Connect a terminal session or configure a development tool

For a single session, copy an HTTP or SOCKS5 address from the menu bar into the tool you’re using. For regular use, open **Tools → Developer Tools** and link Git, npm / pnpm, pip, or Cargo. These links change your user configuration and persist after Barium quits. Unlink the tool when you no longer need the proxy.

## Editions and data

- **Barium** supports System Proxy, TUN, and local ports. It checks for stable releases by default. Open **Tools → Barium** to read the [release notes](releases/v1.0.4.md#english), download updates, and install them when you're ready.
- **Barium Lab** is a separate development build. It has its own data directory, listens on a local port only, and ships without the privileged network helper. See the [build guide](../desktop/README.en.md).
- **Moving to another Mac?** Export an encrypted backup or sync through your own WebDAV server. Keep configuration files, backups, and sync passwords private.

Barium does not supply proxy nodes or subscriptions. The screenshots use sample data.

[Release history](https://github.com/AliceWang-human/Barium/releases) · [Copyright and changes](../COPYRIGHT.md) · [License](../LICENSE)
