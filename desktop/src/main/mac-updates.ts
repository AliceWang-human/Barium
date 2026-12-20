import { session } from 'electron'
import { randomUUID } from 'node:crypto'
import { lstatSync, readFileSync, renameSync, unlinkSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import * as source from '../shared/release-source.json'
import type { DesktopReleaseInfo, DesktopUpdateState } from '../shared/types'

const maxBytes = 512 * 1024
const hour = 60 * 60 * 1000

// The repository is selected at build time. Never trust a URL from a release,
// settings, backup, environment variable or renderer.
function repository(): string | null {
  const { owner, repo } = source
  if (!/^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/i.test(owner) ||
      !/^[a-z0-9][a-z0-9_.-]{0,99}$/i.test(repo) || /^hacbox$/i.test(repo)) return null
  return owner + '/' + repo
}

function versionParts(version: string): number[] {
  if (!/^(?:0|[1-9]\d{0,8})(?:\.(?:0|[1-9]\d{0,8})){2}$/.test(version)) throw new Error('invalid version')
  return version.split('.').map(Number)
}

function newer(candidate: string, current: string): boolean {
  const parts = versionParts(candidate)
  const installed = versionParts(current)
  for (let i = 0; i < parts.length; i++) {
    if (parts[i] !== installed[i]) return parts[i] > installed[i]
  }
  return false
}

async function latest(repo: string, signal: AbortSignal): Promise<DesktopReleaseInfo> {
  // Use an ephemeral Chromium session with the existing system network settings.
  const url = 'https://api.github.com/repos/' + repo + '/releases/latest'
  const response = await session.fromPartition('barium-release-checks', { cache: false }).fetch(url, {
    method: 'GET', redirect: 'error', credentials: 'omit', cache: 'no-store', signal,
    headers: { Accept: 'application/vnd.github+json', 'User-Agent': 'Barium' }
  })
  if (response.status !== 200 || response.redirected || !response.body ||
      Number(response.headers.get('content-length')) > maxBytes) {
    void response.body?.cancel().catch(() => undefined)
    throw new Error('release unavailable')
  }
  const reader = response.body.getReader()
  const cancel = () => void reader.cancel().catch(() => undefined)
  signal.addEventListener('abort', cancel, { once: true })
  const chunks: Uint8Array[] = []
  let bytes = 0
  try {
    for (;;) {
      signal.throwIfAborted()
      const { done, value } = await reader.read()
      if (done) break
      if ((bytes += value.byteLength) > maxBytes) {
        cancel()
        throw new Error('release too large')
      }
      chunks.push(value)
    }
  } finally {
    signal.removeEventListener('abort', cancel)
    reader.releaseLock()
  }
  signal.throwIfAborted()
  const data = JSON.parse(Buffer.concat(chunks).toString('utf8'))
  const tag = data.tag_name
  if (data.draft !== false || data.prerelease !== false || typeof tag !== 'string' || !tag.startsWith('v')) {
    throw new Error('not a stable release')
  }
  versionParts(tag.slice(1))
  const htmlUrl = 'https://github.com/' + repo + '/releases/tag/' + tag
  if (data.html_url !== htmlUrl) throw new Error('unexpected source')
  return {
    latestTag: tag, latestVersion: tag.slice(1), htmlUrl, prerelease: false,
    releaseNotes: typeof data.body === 'string' ? data.body.trim().slice(0, 3000) : '',
    publishedAt: '', singBoxVersion: '', installerAsset: null, updateAsset: null
  }
}

function automaticEnabled(file: string): boolean {
  try {
    const stat = lstatSync(file)
    return stat.isFile() && stat.size <= 128 && JSON.parse(readFileSync(file, 'utf8')).automatic === true
  } catch (error) {
    // A malformed or unreadable preference should never opt the user back in.
    return (error as NodeJS.ErrnoException).code === 'ENOENT'
  }
}

// This checker has no package installer or proxy management capabilities.
export class MacReleaseChecker {
  private readonly repo = repository()
  private readonly file: string
  private state: DesktopUpdateState
  private nextAutomatic = 0
  private pending?: { controller: AbortController; result: Promise<DesktopUpdateState> }

  constructor(dir: string, currentVersion: string, private readonly changed: (state: DesktopUpdateState) => void) {
    this.file = join(dir, 'release-check.json')
    this.state = {
      phase: 'IDLE', currentVersion, checkedAtMs: 0, hasUpdate: false, release: null,
      downloadedBytes: 0, totalBytes: 0, speedBytesPerSec: 0, readyFilePath: '', targetVersion: '', error: null,
      macAutomatic: this.repo ? automaticEnabled(this.file) : undefined
    }
  }

  getState(): DesktopUpdateState { return this.state }

  private publish(patch: Partial<DesktopUpdateState>): DesktopUpdateState {
    this.state = { ...this.state, ...patch }
    this.changed(this.state)
    return this.state
  }

  setAutomatic(automatic: boolean): DesktopUpdateState {
    if (!this.repo || typeof automatic !== 'boolean') throw new Error('Invalid update preference')
    const temp = this.file + '.' + randomUUID()
    writeFileSync(temp, JSON.stringify({ automatic }), { flag: 'wx', mode: 0o600 })
    try {
      renameSync(temp, this.file)
    } catch (error) {
      try { unlinkSync(temp) } catch { /* keep the existing preference */ }
      throw error
    }
    if (!automatic) this.cancel()
    return this.publish({ macAutomatic: automatic })
  }

  cancel(): void {
    const request = this.pending
    if (!request) return
    this.pending = undefined
    request.controller.abort()
    this.publish({ phase: 'IDLE' })
  }

  check(opts?: { silent?: boolean }): Promise<DesktopUpdateState> {
    if (!this.repo || (opts?.silent && (!this.state.macAutomatic || Date.now() < this.nextAutomatic))) {
      return Promise.resolve(this.state)
    }
    if (this.pending) return this.pending.result
    const controller = new AbortController()
    const { signal } = controller
    let timer: ReturnType<typeof setTimeout>
    const cancelled = new Promise<never>((_, reject) => {
      signal.addEventListener('abort', () => reject(signal.reason), { once: true })
      timer = setTimeout(() => controller.abort(), 12_000)
    })
    const result = Promise.race([latest(this.repo, signal), cancelled]).then(release => {
      if (controller !== this.pending?.controller || signal.aborted) return this.state
      const hasUpdate = newer(release.latestVersion, this.state.currentVersion)
      this.nextAutomatic = Date.now() + 6 * hour
      return this.publish({ phase: 'IDLE', checkedAtMs: Date.now(), release, hasUpdate, error: null })
    }).catch(() => {
      if (controller !== this.pending?.controller) return this.state
      this.nextAutomatic = Date.now() + hour / 2
      return this.publish({ phase: 'FAILED', error: 'mac_update_unavailable' })
    }).finally(() => {
      clearTimeout(timer)
      if (controller === this.pending?.controller) this.pending = undefined
    })
    this.pending = { controller, result }
    this.publish({ phase: 'CHECKING', error: null })
    return result
  }
}
