# Install and use Barium

[Home](../README.en.md) · [简体中文](guide.md) · [Website](en.md) · [Download for Mac](https://github.com/AliceWang-human/Barium/releases/latest) · [Build from source](../desktop/README.en.md)

You'll need a Mac with Apple silicon running macOS 13 or later.

## Installation

On the release page, download the file ending in `macos-arm64.dmg`. Open the disk image, drag Barium into **Applications**, then open it from there.

<details>
<summary>macOS can't verify the developer</summary>

The current build has an ad hoc signature and hasn't been notarized by Apple. macOS may prevent it from opening the first time.

Only consider an exception if you downloaded Barium from this project's release page, understand the risks, and trust this build. After trying to open Barium, go to **System Settings → Privacy & Security**. Under **Security**, look for Barium, click **Open Anyway**, and follow the prompts. Leave system-wide security protections enabled.

If macOS reports that the app is damaged, contains malware, or will damage your computer, stop the installation. Do not override that warning. See [Apple's guide to safely opening apps](https://support.apple.com/en-us/102445).

</details>

## Your first connection

> **Already using another proxy?** Keep that connection running. Before you connect in Barium, turn off both **System Proxy** and **TUN Mode** in Barium. Use its local port only, and make sure the two clients listen on different ports.

1. Open **Profiles → Add Profile** and paste your subscription URL. For node links, Clash YAML, or sing-box JSON, choose **Paste Text**.
2. Select a node in **Proxies**. Click **Test All** to compare latency across the group.
3. On the **Dashboard**, choose how apps connect, then click **Connect**. Local port mode needs no administrator approval.

### Network permissions

The first time you use System Proxy or TUN, approve the request from a Mac administrator account. You can review or revoke access under **Tools → Settings → Network permissions**. The grant stays on this Mac across connections and mode changes. An update to the core or helper may require a new approval.

**Authorized** means System Proxy and TUN are available. The helper starts on demand and exits after restoring your settings on disconnect. To migrate from the old background service, disconnect Barium and choose **Reauthorize**. This also removes the old startup job.

## Choose which apps use Barium

| Apps | Dashboard settings |
| --- | --- |
| Apps that follow macOS proxy settings | Turn on **System Proxy**. |
| Apps you want to include or exclude individually | Turn on **TUN Mode** and set up the list in **Tools → TUN Per-App**. |
| Just a terminal or an app you configure manually | Leave both switches off and connect. In the menu bar, choose **Copy HTTP Address** or **Copy SOCKS5 Address**. Enter the address in the app. The default is `127.0.0.1:17891`. |

System Proxy and TUN are mutually exclusive. While disconnected, the switches set your preference for the next connection. Turning both off while connected leaves the local port open. Click **Disconnect** to stop listening on that port. Switching TUN on or off can interrupt downloads and calls.

On a fresh install of [v1.0.0](https://github.com/AliceWang-human/Barium/releases/tag/v1.0.0), both switches are off. A new v1.0.1 profile starts with System Proxy selected and auto-connect off. Upgrades preserve your connection settings and any dashboard layout you've chosen. To change the layout, open **Home Style** at the top right of the Dashboard.

### Route just your browser through the proxy

Open **Tools → TUN Per-App** and turn on **Enable TUN Per-App**. Choose **Proxy Selected** and select your browser. To keep a video calling app on a direct connection instead, choose **Bypass Selected** and select that app. Check that **TUN Mode** is on in the Dashboard.

**Rule**, **Global**, and **Direct** control how Barium routes traffic it receives. Global only applies to traffic that reaches Barium. Direct bypasses the per-app list. To see a connection's destination and which rule matched, open **Tools → Connections**.

### Set up a proxy for developer tools

Connect with both switches off. In **Tools → Developer Tools**, click **Link** for Git, npm / pnpm, pip, or Cargo. Linking changes the tool's user-wide configuration. The setting persists after Barium quits. Click **Unlink** before you stop using the proxy so the tool won't try to reach a closed port.

## Updates and privacy

Barium checks for stable releases by default. Turn this off in **Tools → Settings → Automatic Update Checks**, or check manually under **Tools → Barium**.

Starting with v1.0.4, choose **Download Update** in the prompt or on the update page. You can keep using your connection or cancel the download. Once verification finishes, disconnect Barium, choose **Install and Restart**, and confirm. Barium stays disconnected on this first restart. Your usual startup preferences apply on subsequent launches.

To install an update in the app, run Barium from Applications with permission to replace it. If you have v1.0.3 or earlier, install the new version manually once.

Update checks request public release information from GitHub without sending your nodes, subscriptions, or local configuration. Checking your exit IP, refreshing subscriptions, and testing connections contact the respective services. Keep credentials out of shared configurations, backups, and logs. Only enable cloud sync with storage you control.

You can review the first-launch disclaimer in Settings. Use configurations you trust and follow local laws and network policies. See the [copyright and license notice](../COPYRIGHT.md) for terms and limitations.
