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
  const shift = key.startsWith('shift+')
  const main = key.split('+').pop()!
  const label = main === 'plus' ? '+' : main === 'enter' ? 'Enter' : main.toUpperCase()
  return (mac ? shift ? '⌘⇧' : '⌘' : shift ? 'Ctrl+Shift+' : 'Ctrl+') + label
}

const workspaceKeys = catalog.filter(item => item.group === 'formula' || item.group === 'preview')
export function primaryShortcut(e: KeyboardEvent, mac: boolean) {
  return !e.defaultPrevented && !e.isComposing && !e.altKey && e.metaKey === mac && e.ctrlKey !== mac
}
function normalizeKey(key: string, shift: boolean) {
  return key === '+' || key === '=' ? 'plus' : (shift ? 'shift+' : '') + key.toLowerCase()
}
export function workspaceAction(e: KeyboardEvent, mac: boolean, changes: Overrides) {
  if (!primaryShortcut(e, mac)) return
  const key = normalizeKey(e.key, e.shiftKey)
  if (!key) return
  const action = workspaceKeys.find(item => (mac || !item.mac) && binding(item, changes) === key)?.id
  return action === 'compile-enter' ? 'compile' : action
}

// Both the AppKit menu interceptor and WebView key events use the same validation.
export function recordedShortcut(id: string, key: string, shift: boolean, mac: boolean, changes: Overrides) {
  const normalized = normalizeKey(key, shift)
  const taken = conflict(id, normalized, changes)
  if (taken) return { key: normalized, error: '已用于「' + taken + '」' }
  if (!/^(shift\+)?[a-z]$/.test(normalized)) {
    return { key: '', error: mac ? '请按 ⌘ 或 ⌘⇧ 加英文字母' : '请按 Ctrl 或 Ctrl+Shift 加英文字母' }
  }
  return { key: normalized, error: '' }
}
