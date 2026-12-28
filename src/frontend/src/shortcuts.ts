import catalog from './shortcuts.json' with { type: 'json' }
import type { Settings } from './bridge'

export type Overrides = Settings['shortcuts']
export type Shortcut = typeof catalog[number]
export const shortcuts = catalog
export function binding(item: Shortcut, changes: Overrides) {
  return changes?.[item.id] ?? item.key
}

export function rebind(item: Shortcut, key: string, changes: Overrides) {
  const next = { ...changes }
  if (key === item.key) delete next[item.id]
  else next[item.id] = key
  return next
}

export function conflict(id: string, key: string, changes: Overrides) {
  if (!key) return
  return catalog.find(item => item.id !== id && binding(item, changes) === key)?.label
}

export function formatShortcut(key: string, mac: boolean) {
  if (!key) return '未设置'
  const shift = key.includes('shift+')
  const option = key.startsWith('alt+')
  const main = key.split('+').pop()!
  const label = main === 'plus' ? '+' : main === 'enter' ? 'Enter' : main.toUpperCase()
  const prefix = mac
    ? '⌘' + (option ? '⌥' : '') + (shift ? '⇧' : '')
    : 'Ctrl+' + (option ? 'Alt+' : '') + (shift ? 'Shift+' : '')
  return prefix + label
}

const workspaceKeys = catalog.filter(item => item.group === 'formula' || item.group === 'preview' || item.group?.endsWith('Format'))
export function primaryShortcut(e: KeyboardEvent, mac: boolean, allowOption = false) {
  return !e.defaultPrevented && !e.isComposing && (!e.altKey || (allowOption && (mac || e.shiftKey))) && e.metaKey === mac && e.ctrlKey !== mac
}
// Option can turn the typed letter into a symbol (e.g. Option+C produces ç).
export function shortcutLetter(e: KeyboardEvent) {
  return e.altKey && /^Key[A-Z]$/.test(e.code) ? e.code.slice(3) : e.key
}
function normalizeKey(key: string, shift: boolean, option = false) {
  if (option) return /^[a-z]$/i.test(key) ? (shift ? 'alt+shift+' : 'alt+') + key.toLowerCase() : ''
  return key === '+' || key === '=' ? 'plus' : (shift ? 'shift+' : '') + key.toLowerCase()
}
export function workspaceAction(e: KeyboardEvent, mac: boolean, changes: Overrides) {
  if (!primaryShortcut(e, mac, true)) return
  const key = normalizeKey(shortcutLetter(e), e.shiftKey, e.altKey)
  if (!key) return
  const action = workspaceKeys.find(item => (mac || !item.mac) && binding(item, changes) === key)?.id
  return action === 'compile-enter' ? 'compile' : action
}

// Both the AppKit menu interceptor and WebView key events use the same validation.
export function recordedShortcut(id: string, key: string, shift: boolean, mac: boolean, changes: Overrides, option = false) {
  const normalized = option && !mac && !shift ? '' : normalizeKey(key, shift, option)
  const taken = conflict(id, normalized, changes)
  if (taken) return { key: normalized, error: '已用于「' + taken + '」' }
  if (!/^(alt\+)?(shift\+)?[a-z]$/.test(normalized)) {
    return { key: '', error: mac ? '请按 ⌘、⌘⇧、⌘⌥ 或 ⌘⌥⇧ 加英文字母' : '请按 Ctrl、Ctrl+Shift 或 Ctrl+Alt+Shift 加英文字母' }
  }
  return { key: normalized, error: '' }
}
