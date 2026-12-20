// Count Unicode code points as the core does. Never trim a valid passphrase.
export function validBackupPassword(value: unknown): value is string {
  return typeof value === 'string' && value.length <= 1024 && Array.from(value).length >= 12 &&
    /[^\p{White_Space}\uFEFF]/u.test(value) && !/[\uD800-\uDFFF]/u.test(value) &&
    new TextEncoder().encode(value).byteLength <= 1024
}

export interface BackupSelection {
  id: string
  encrypted: boolean
}

export interface BackupCounts {
  profiles: number
  groups: number
  rules: number
  policyGroups: number
}

export type BackupIssue = 'backup_invalid' | 'backup_password' | 'backup_too_large' |
  'backup_stale' | 'backup_requires_stopped' | 'backup_failed'

export type BackupResult<T> = { ok: true; value: T } | { ok: false; error: BackupIssue }

export interface MacBackupBridge {
  save(password: string): Promise<BackupResult<boolean>>
  choose(): Promise<BackupResult<BackupSelection | null>>
  preview(id: string, password: string): Promise<BackupResult<BackupCounts>>
  confirm(id: string): Promise<BackupResult<boolean>>
  discard(id: string): Promise<void>
}
