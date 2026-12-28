import catalog from './shortcuts.json' with { type: 'json' }
import type { Settings } from './bridge'

export type Overrides = Settings['shortcuts']
export type Shortcut = typeof catalog[number]
export const shortcuts = catalog
export function binding(item: Shortcut, changes: Overrides) {
  return changes?.[item.id] ?? item.key
}

export function conflict(id: string, key: string, changes: Overrides) {
  return catalog.find(item => item.id !== id && binding(item, changes) === key)?.label
}

export function formatShortcut(key: string, mac: boolean) {
  const shift = key.startsWith('shift+')
  const main = key.split('+').pop()!
  const label = main === 'plus' ? '+' : main === 'enter' ? 'Enter' : main.toUpperCase()
  return (mac ? shift ? '⌘⇧' : '⌘' : shift ? 'Ctrl+Shift+' : 'Ctrl+') + label
}

const workspaceKeys = catalog.filter(item => item.group === 'formula' || item.group === 'preview')
export function primaryShortcut(e: KeyboardEvent, mac: boolean) {
  return !e.defaultPrevented && !e.isComposing && !e.altKey && e.metaKey === mac && e.ctrlKey !== mac
}
export function workspaceAction(e: KeyboardEvent, mac: boolean, changes: Overrides) {
  if (!primaryShortcut(e, mac)) return
  const key = e.key === '+' || e.key === '=' ? 'plus' : (e.shiftKey ? 'shift+' : '') + e.key.toLowerCase()
  const action = workspaceKeys.find(item => (mac || !item.mac) && binding(item, changes) === key)?.id
  return action === 'compile-enter' ? 'compile' : action
}
