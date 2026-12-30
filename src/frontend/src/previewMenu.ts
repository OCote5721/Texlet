import formats from './formats.json' with { type: 'json' }
import { binding, shortcuts, type Overrides } from './shortcuts.ts'

export type TransferAction = 'copy' | 'save' | 'drag'
export type MenuChoice = { title: string; divider: boolean; shortcut: string }
type Command = { shortcut?: string; title: string; icon: string; divider: boolean; disabled: boolean; choices?: MenuChoice[] }

// The native menu and WebView fallback count actionable leaves from zero.
// Capture the callbacks at popup time, including the one-shot format selection.
export function previewMenu(mac: boolean, ready: boolean, current: string, changes: Overrides,
  transfer: (action: TransferAction, format: string) => void, open: (clipboard: boolean) => void,
  duplicate: () => void, history: () => void, original?: string, favorite?: () => void) {
  const items: Command[] = []
  const run: (() => void)[] = []
  function group(action: 'copy' | 'save', title: string, icon: string) {
    const shortcut = binding(shortcuts.find(item => item.id === action)!, changes)
    const label = formats.find(f => f.value === (original || current))?.label ?? current
    const choices = [{ title: (original ? '原格式 · ' : '默认格式 · ') + label, divider: false, shortcut }]
    run.push(() => transfer(action, ''))
    for (const f of formats) {
      const item = shortcuts.find(item => item.id === action + ':' + f.value)!
      choices.push({ title: f.label, divider: choices.length === 1, shortcut: binding(item, changes) })
      run.push(() => transfer(action, f.value))
    }
    items.push({ title, icon, choices, divider: false, disabled: false })
  }
  function command(title: string, icon: string, divider: boolean, callback: () => void, id?: string) {
    items.push({ title, icon, divider, disabled: false, shortcut: id ? binding(shortcuts.find(i => i.id === id)!, changes) : undefined })
    run.push(callback)
  }
  if (ready && mac) group('copy', '复制为', 'doc.on.doc')
  if (ready) group('save', '导出为', 'square.and.arrow.up')
  if (ready && favorite) command('加入收藏库', 'star', false, favorite, 'favorite')
  if (mac) command('粘贴公式', 'doc.on.clipboard', ready, () => open(true))
  command('打开公式…', 'folder', !mac && ready, () => open(false))
  command('新建独立副本', 'plus.square.on.square', true, duplicate)
  command('历史记录与收藏库…', 'clock', false, history, 'history')
  return { items, run }
}
