import React, { useState } from 'react'
import { desktopNetwork } from '@shared/types'
import { PrismConfirmDialog, PrismDialog, PrismPillButton, PrismSettingRow } from '@/prism/PrismKit'
import { useAppStore } from '@/store/useAppStore'
import { macEdition } from '@/utils/identity'
import { canInstallMacService, canRevokeMacService, macModeReady, macNetworkError, macServiceRecovering, macText } from '@/utils/macAccess'

export const MacNetworkService: React.FC<{ dialog?: boolean }> = ({ dialog = false }) => {
  const language = useAppStore(s => s.settings?.language)
  const t = macText(language)
  const core = useAppStore(s => s.coreDisconnected ? null : s.status)
  const privilege = useAppStore(s => s.privilege)
  const target = useAppStore(s => s.tunPromptTarget)
  const close = useAppStore(s => s.closeTunPrompt)
  const action = useAppStore(s => s.macServiceAction)
  const networkAction = useAppStore(s => s.macNetworkAction)
  const issue = useAppStore(s => s.macServiceIssue)
  const manage = useAppStore(s => s.manageMacService)
  const epoch = useAppStore(s => s.connectionEpoch)
  const [confirm, setConfirm] = useState<{ instance?: string; epoch: number } | null>(null)
  const caps = desktopNetwork(macEdition, core?.macNetwork)
  if (macEdition !== 'release' || (!caps.systemProxy && !caps.tun)) return null
  if (dialog && ((target !== 'tun' && target !== 'systemProxy') || !caps[target])) return null

  const title = t('系统权限服务', '系統權限服務', 'System permission service')
  const known = privilege?.platform === 'darwin'
  const recovering = macServiceRecovering(privilege) || Boolean(core?.proxyRecoveryPending)
  const ready = macModeReady(privilege, caps.tun ? 'tun' : 'systemProxy')
  const updating = privilege?.message === 'mac_network_update_required'
  const canInstall = !recovering && canInstallMacService(privilege)
  const canRevoke = canRevokeMacService(core, privilege, networkAction)
  const busy = Boolean(action)
  const status = recovering ? t('待恢复', '待復原', 'Recovery pending')
    : ready ? t('已授权', '已授權', 'Authorized')
    : !known ? t('状态未知', '狀態未知', 'Unknown')
    : !privilege.serviceInstalled ? t('未授权', '未授權', 'Not authorized')
    : updating ? t('需要更新', '需要更新', 'Update required')
    : !privilege.serviceRunning ? t('未运行', '未執行', 'Not running')
    : t('TUN 未就绪', 'TUN 未就緒', 'TUN unavailable')
  const revoke = t('撤销权限', '撤銷權限', 'Revoke access')
  const check = (
    <PrismPillButton size="sm" variant="ghost" disabled={busy} onClick={() => void manage('check')}>
      {action === 'check' ? t('正在检查…', '正在檢查…', 'Checking…') : t('重新检查', '重新檢查', 'Check again')}
    </PrismPillButton>
  )
  const grant = canInstall && (
    <PrismPillButton size="sm" variant="primary" disabled={busy} onClick={() => void manage('install')}>
      {action === 'install' ? t('正在授权…', '正在授權…', 'Authorizing…')
        : updating ? t('更新服务', '更新服務', 'Update service')
        : privilege?.serviceInstalled ? t('重新授权', '重新授權', 'Reauthorize')
        : t('授予权限', '授予權限', 'Grant access')}
    </PrismPillButton>
  )
  const badge = <span role="status" className="whitespace-nowrap text-[13px]" style={{
    color: recovering ? 'var(--hb-amber)' : ready ? 'var(--hb-green)' : 'var(--hb-text-muted)'
  }}>{status}</span>
  const feedback = issue || (recovering ? macNetworkError('mac_network_recovery_pending', language)
    : updating ? t('请先断开 Barium，再授权更新系统权限服务。', '請先中斷 Barium，再授權更新系統權限服務。',
      'Disconnect Barium before authorizing the service update.') : '')
  const message = feedback && <p role={issue ? 'alert' : 'status'} className="text-[13px] leading-relaxed"
    style={{ color: issue ? 'var(--hb-red)' : 'var(--hb-text-muted)' }}>{feedback}</p>

  // A connection prompt may request a grant, but never offer to remove a working service.
  if (dialog) {
    const modes = [caps.systemProxy && t('系统代理', '系統代理', 'System Proxy'), caps.tun && 'TUN']
      .filter(Boolean).join(t('和', '和', ' and '))
    return (
      <PrismDialog open title={title} onClose={close} closeLabel={t('关闭', '關閉', 'Close')} widthClass="max-w-md">
        <div className="space-y-3" aria-busy={busy}>
          {badge}
          {canInstall && <p className="text-[13px] leading-relaxed">
            {t(`使用${modes}需要安装系统权限服务。请在 macOS 提示时授权。仅使用本地端口无需授权。`,
              `使用${modes}需要安裝系統權限服務。請在 macOS 提示時授權。只用本機連接埠無須授權。`,
              `Install the service for ${modes}. Approve when macOS asks for administrator access. The local port works without it.`)}
          </p>}
          {message}
          <div className="flex items-center justify-end gap-2">{check}{grant}</div>
        </div>
      </PrismDialog>
    )
  }

  const disconnect = t('请先断开 Barium，再撤销权限。', '請先中斷 Barium，再撤銷權限。', 'Disconnect Barium before revoking access.')
  const showConfirm = confirm && canRevoke && !busy && confirm.instance === core?.serverInstanceId && confirm.epoch === epoch
  return (
    <section aria-label={title} aria-busy={busy}>
      <PrismSettingRow glyph="Key" title={title} trailing={
        <div className="flex items-center gap-3">
          {badge}
          {ready && !recovering ? (
            <span title={canRevoke ? undefined : disconnect}>
              <PrismPillButton size="sm" variant="ghost" disabled={busy || !canRevoke}
                onClick={() => setConfirm({ instance: core?.serverInstanceId, epoch })}>
                {action === 'revoke' ? t('正在撤销…', '正在撤銷…', 'Revoking…') : revoke}
              </PrismPillButton>
            </span>
          ) : grant || check}
        </div>
      } />
      {message && <div className="pl-[51px] pr-[18px] pb-3">{message}</div>}
      {showConfirm && <PrismConfirmDialog open destructive title={t('撤销 Barium 的系统权限？', '撤銷 Barium 的系統權限？', 'Revoke Barium’s system access?')}
        confirmText={revoke} cancelText={t('取消', '取消', 'Cancel')} onClose={() => setConfirm(null)}
        onConfirm={() => { setConfirm(null); void manage('revoke') }}>
        {t('macOS 将请求管理员授权，移除 Barium 的辅助服务并关闭系统代理和 TUN 开关。节点、分应用名单和本地端口设置会保留。',
          'macOS 將要求管理員授權，移除 Barium 的輔助服務並關閉系統代理和 TUN 開關。節點、分應用名單和本機連接埠設定會保留。',
          'macOS will ask for approval to remove the Barium helper and turn off System Proxy and TUN in Barium. Your nodes, app lists and local port settings will be kept.')}
      </PrismConfirmDialog>}
    </section>
  )
}
