// Bump only when the terms change. A language change or routine app update
// should not interrupt a subsequent launch.
export const MAC_NOTICE_REVISION = 1
export const MAC_COPYRIGHT = 'Barium © 2026 Barium contributors\nHacBox © 2026 hacrubin'

// The main process has only the system locale before the core opens settings.
// Settings supplies the selected app language when the user reads this again.
export function macNotice(language: string, lab: boolean) {
  const locale = language.replace(/_/g, '-').toLowerCase()
  const name = lab ? 'Barium Lab' : 'Barium'
  if (/^zh-(hant|tw|hk|mo)(-|$)/.test(locale)) {
    return {
      title: '免責聲明',
      agree: '同意並繼續',
      exit: '結束',
      close: '關閉',
      temporary: '本次同意僅在此次使用期間有效。無法儲存確認記錄，下次開啟時將再次詢問。',
      paragraphs: [
        `${name} 是以 HacBox 為基礎的獨立修改版，採用 sing-box 核心。本專案不提供節點、訂閱或網路接取服務，也不為第三方服務背書。`,
        '請遵守所在地法律及網路使用規範。請自行核實設定來源，代理營運者可能取得連線資訊。',
        lab
          ? '此版本僅提供本機連接埠。請確認哪些應用程式會將流量轉送至此連接埠。'
          : '系統代理或 TUN 可能改變其他應用程式的網路連線。自動檢查更新預設會向 GitHub 查詢版本，可在設定中關閉。',
        '軟體依現況提供。在適用法律允許的範圍內，開發者不保證服務不中斷，也不對使用所致的損失承擔責任。法定權利及 GPL-3.0-or-later 授予的權利不受影響。'
      ]
    }
  }
  if (/^zh(-|$)/.test(locale)) {
    return {
      title: '免责声明',
      agree: '同意并继续',
      exit: '退出',
      close: '关闭',
      temporary: '本次同意仅在当前会话有效。无法保存确认记录，下次启动时将再次询问。',
      paragraphs: [
        `${name} 是基于 HacBox 的独立修改版，使用 sing-box 内核。本项目不提供节点、订阅或网络接入服务，也不为第三方服务背书。`,
        '请遵守所在地法律和网络使用规定。请自行核实配置来源，代理运营者可能获取连接信息。',
        lab
          ? '此版本仅提供本地端口。请确认哪些应用会将流量转发到此端口。'
          : '系统代理或 TUN 可能改变其他应用的网络连接。自动检查更新默认会向 GitHub 查询版本，可在设置中关闭。',
        '软件按现状提供。在适用法律允许的范围内，开发者不保证服务不中断，也不对使用造成的损失承担责任。法定权利和 GPL-3.0-or-later 授予的权利不受影响。'
      ]
    }
  }
  return {
    title: 'Disclaimer',
    agree: 'Agree and continue',
    exit: 'Quit',
    close: 'Close',
    temporary: 'Your choice applies to this session. It could not be saved, so you will be asked again next time.',
    paragraphs: [
      `${name} is an independent modification of HacBox using sing-box. The project supplies no proxy nodes, subscriptions or network access and does not endorse third-party providers.`,
      'Follow local laws and network policies. Verify configuration sources. Proxy operators may see connection information.',
      lab
        ? 'This edition provides a local port only. Review which apps send traffic to it.'
        : 'System Proxy and TUN can affect other apps. Automatic update checks contact GitHub by default. You can turn them off in Settings.',
      'The software is provided as is. To the extent permitted by law, the developers do not guarantee uninterrupted operation or accept liability for losses from use. Your statutory rights and GPL-3.0-or-later rights remain unchanged.'
    ]
  }
}
