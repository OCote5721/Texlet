import { test } from 'node:test'
import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { digest } from './stamp.mjs'
import { compactArchives } from './compact.mjs'

test('archive keeps mismatched or running applications and preserves the ZIP', { skip: process.platform !== 'darwin' }, t => {
  const tmp = fileURLToPath(new URL('../../tmp/', import.meta.url))
  mkdirSync(tmp, { recursive: true })
  const root = mkdtempSync(join(tmp, 'archive-test-'))
  t.after(() => rmSync(root, { recursive: true }))
  const dir = join(root, 'archive/0.1.0-build1')
  const app = join(dir, 'Test.app')
  const binary = join(app, 'Contents/MacOS/Test')
  const saved = join(root, 'tmp/retired/0.1.0-build1.app')
  const name = 'Test-build1-macos-arm64.zip'
  mkdirSync(join(app, 'Contents/MacOS'), { recursive: true })
  writeFileSync(binary, 'original')
  execFileSync('zip', ['-qr', name, 'Test.app'], { cwd: dir })
  const hash = digest(readFileSync(join(dir, name)))
  writeFileSync(join(dir, 'BUILD_INFO.md'), 'invalid')
  compactArchives(root, 'Test')
  assert.ok(existsSync(binary))
  writeFileSync(join(dir, 'BUILD_INFO.md'), '](' + name + ') · SHA-256 `' + hash + '`')
  writeFileSync(binary, 'edited')
  compactArchives(root, 'Test')
  assert.ok(existsSync(binary))
  writeFileSync(binary, 'original')
  const fd = openSync(binary, 'r')
  try {
    compactArchives(root, 'Test')
    assert.ok(!existsSync(app) && existsSync(saved))
  } finally { closeSync(fd) }
  compactArchives(root, 'Test')
  assert.ok(!existsSync(saved))
  assert.equal(digest(readFileSync(join(dir, name))), hash)
})
