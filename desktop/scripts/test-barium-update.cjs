// Offline checks: fake GitHub metadata, in-memory session and disposable preferences only.
const { test } = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const os = require('node:os')
const path = require('node:path')
const vm = require('node:vm')
const ts = require('typescript')

const program = new vm.Script(ts.transpile(fs.readFileSync(path.join(__dirname, '../src/main/mac-updates.ts'), 'utf8'), {
  module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022
}))
const repo = { owner: 'example', repo: 'Barium' }
const release = (tag = 'v1.1.0', fields = {}) => ({
  tag_name: tag, draft: false, prerelease: false, body: '  Notes  ',
  html_url: 'https://github.com/example/Barium/releases/tag/' + tag, ...fields
})

function fixture(t, source = repo) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'release-check-'))
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }))
  let now = 1_000_000, timer
  const calls = [], events = []
  const f = {
    dir, calls, events,
    file: path.join(dir, 'release-check.json'),
    advance(ms) { now += ms },
    timeout() { timer() },
    reply: () => Response.json(release())
  }
  const modules = {
    '../shared/release-source.json': source,
    'node:fs': fs, 'node:path': path, 'node:crypto': require('node:crypto'),
    electron: {
      session: {
        fromPartition(name, { cache }) {
          assert.equal(name, 'barium-release-checks')
          assert.equal(cache, false)
          return {
            fetch(url, options) {
              calls.push({ url, options })
              return f.reply(options.signal)
            }
          }
        }
      }
    }
  }
  const exports = {}
  program.runInNewContext({
    exports, require(name) { assert(name in modules); return modules[name] },
    Buffer, AbortController, Date: { now: () => now },
    setTimeout(fn, delay) { assert.equal(delay, 12_000); timer = fn; return fn },
    clearTimeout(fn) { if (timer === fn) timer = undefined }
  })
  f.create = () => new exports.MacReleaseChecker(dir, '1.0.0', state => events.push(state))
  f.client = f.create()
  return f
}

test('only the configured public GitHub release is checked, with no installer or credentials', async t => {
  const f = fixture(t)
  assert.equal(f.client.getState().macAutomatic, true)
  const st = await f.client.check({ silent: true })
  assert.equal(st.hasUpdate, true)
  assert.equal(st.release.latestTag, 'v1.1.0')
  assert.equal(st.release.htmlUrl, 'https://github.com/example/Barium/releases/tag/v1.1.0')
  assert.equal(st.release.releaseNotes, 'Notes')
  assert.equal(st.release.updateAsset, null)
  assert.equal(st.release.installerAsset, null)
  assert.equal(st.readyFilePath, '')
  assert.equal(st.currentVersion, '1.0.0')
  assert.equal(f.calls.length, 1)
  assert.equal(f.calls[0].url, 'https://api.github.com/repos/example/Barium/releases/latest')
  const options = f.calls[0].options
  assert.equal(options.method, 'GET')
  assert.equal(options.credentials, 'omit')
  assert.equal(options.redirect, 'error')
  assert.equal(options.cache, 'no-store')
  assert.deepEqual(Object.keys(options.headers).sort(), ['Accept', 'User-Agent'])
  assert.equal(options.body, undefined)
  assert.deepEqual(f.events.map(s => s.phase), ['CHECKING', 'IDLE'])
  assert.deepEqual(fs.readdirSync(f.dir), [])
})

test('missing, unsafe or upstream configuration stays offline, including manual requests', async t => {
  for (const source of [
    { ...repo, owner: '' }, { ...repo, owner: 'x/y' }, { ...repo, repo: '../repo' },
    { ...repo, repo: 'repo?query' }, { owner: 'hacrubin', repo: 'HacBox' }
  ]) {
    const f = fixture(t, source)
    assert.equal(f.client.getState().macAutomatic, undefined)
    assert.throws(() => f.client.setAutomatic(true))
    await f.client.check({ silent: true })
    await f.client.check()
    assert.equal(f.calls.length, 0)
  }
})

test('numeric stable versions only, no draft, prerelease, repository mismatch or arbitrary URL', async t => {
  const f = fixture(t)
  for (const tag of ['v1.0.0', 'v0.99.10', 'v1.0.1', 'v1.10.0', 'v2.0.0']) {
    f.reply = () => Response.json(release(tag))
    const state = await f.client.check()
    assert.equal(state.phase, 'IDLE')
    assert.equal(state.hasUpdate, ['v1.0.1','v1.10.0','v2.0.0'].includes(tag))
  }
  const clean = f.create()
  for (const r of [
    release('v2.0.0-beta.1'), release('v2.0.0.1'), release('v01.0.1'), release('1.0.2'),
    release('v2.0.0/other'), release('v2.0.0', { draft: true }), release('v2.0.0', { prerelease: true }),
    release('v2.0.0', { html_url: 'https://github.com/example/Other/releases/tag/v2.0.0' }),
    release('v2.0.0', { html_url: 'https://example.invalid/download' }), {}
  ]) {
    f.reply = () => Response.json(r)
    const st = await clean.check()
    assert.equal(st.phase, 'FAILED')
    assert.equal(st.hasUpdate, false)
    assert.equal(st.release, null)
  }
})

test('automatic preference is per-device and survives relaunch, manual checks work while off', async t => {
  const f = fixture(t)
  assert.throws(() => f.client.setAutomatic('true'))
  f.client.setAutomatic(false)
  assert.equal(fs.statSync(f.file).mode & 0o777, 0o600)
  const next = f.create()
  assert.equal(next.getState().macAutomatic, false)
  await next.check({ silent: true })
  assert.equal(f.calls.length, 0)
  assert.equal((await next.check()).hasUpdate, true)
  assert.equal(f.calls.length, 1)
  next.setAutomatic(true)
  assert.equal(f.create().getState().macAutomatic, true)
  fs.writeFileSync(f.file, 'bad')
  assert.equal(f.create().getState().macAutomatic, false)
  const other = path.join(f.dir, 'other')
  fs.renameSync(f.file, other)
  fs.symlinkSync(other, f.file)
  assert.equal(f.create().getState().macAutomatic, false)
  next.setAutomatic(false)
  assert.equal(fs.readFileSync(other, 'utf8'), 'bad')
})

test('concurrent triggers coalesce and successful checks are throttled, manual checks can retry', async t => {
  const f = fixture(t)
  const p = f.client.check({ silent: true })
  assert.equal(f.client.check(), p)
  await p
  f.advance(6 * 3600_000 - 1)
  await f.client.check({ silent: true })
  assert.equal(f.calls.length, 1)
  f.advance(1)
  await f.client.check({ silent: true })
  assert.equal(f.calls.length, 2)
  await f.client.check()
  assert.equal(f.calls.length, 3)
})

test('timeout, malformed and oversized metadata, and network errors cannot be mistaken for up-to-date', async t => {
  const f = fixture(t)
  f.reply = () => new Promise(() => {})
  const p = f.client.check({ silent: true })
  f.timeout()
  assert.equal((await p).phase, 'FAILED')
  assert.equal(f.calls[0].options.signal.aborted, true)
  f.advance(30 * 60_000 - 1)
  await f.client.check({ silent: true })
  assert.equal(f.calls.length, 1)
  f.reply = () => new Response('Not found', { status: 404 })
  f.advance(1)
  assert.equal((await f.client.check({ silent: true })).phase, 'FAILED')
  assert.equal(f.calls.length, 2)
  for (const cb of [
    () => new Response('{'), () => new Response('x'.repeat(512 * 1024 + 1)),
    () => Response.json(release(), { headers: { 'content-length': '530000' } }),
    () => { throw new Error('private connection details') }
  ]) {
    f.reply = cb
    const state = await f.client.check()
    assert.equal(state.phase, 'FAILED')
    assert.equal(state.error, 'mac_update_unavailable')
    assert.equal(state.checkedAtMs, 0)
  }
})

test('opting out or quitting cancels an in-flight operation and ignores late metadata', async t => {
  for (const action of ['optout', 'cancel']) {
    const f = fixture(t)
    let finish
    f.reply = () => new Promise(resolve => { finish = resolve })
    const p = f.client.check({ silent: true })
    if (action === 'optout') f.client.setAutomatic(false)
    else f.client.cancel()
    assert.equal(f.calls[0].options.signal.aborted, true)
    assert.equal((await p).phase, 'IDLE')
    finish(Response.json(release()))
    await new Promise(resolve => setImmediate(resolve))
    assert.equal(f.client.getState().hasUpdate, false)
    assert.equal(f.events.some(state => state.hasUpdate), false)
  }
})
