<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import type { MenuChoice } from '../previewMenu'
import { formatShortcut } from '../shortcuts'
import { trashPath } from './actionIcons'
import { claimFlyout, releaseFlyout } from './flyout'
type MenuItem = { title: string, icon: string, disabled?: boolean, divider?: boolean, destructive?: boolean, choices?: MenuChoice[], shortcut?: string }

const props = defineProps<{ anchor: HTMLElement, point?: { x: number; y: number }, items: MenuItem[] }>()
const emit = defineEmits<{ choose: [index: number], close: [] }>()
const panel = ref<HTMLDivElement>()
const icons: Record<string, string> = {
  star: 'M12 3l2.8 5.8 6.4.9-4.6 4.5 1.1 6.4-5.7-3-5.7 3 1.1-6.4-4.6-4.5 6.4-.9Z',
  back: 'M15 5l-7 7 7 7',
  'info.circle': 'M12 22a10 10 0 1 1 0-20 10 10 0 1 1 0 20 M12 11v6 M12 7v.5',
  toolbox: 'M3 7h18v13H3zM8 7V4h8v3M3 12h18M9 11v3h6v-3',
  quit: 'M12 2v10M6 5a9 9 0 1 0 12 0',
  folder: 'M2 5h7l2 2h11v12H2z',
  'square.and.arrow.up': 'M8 9H4v12h16V9h-4M12 15V2m-5 5 5-5 5 5',
  'doc.on.clipboard': 'M8 5H5v16h14V5h-3M9 3h6v4H9zM9 12h6m-6 4h6',
  'doc.on.doc': 'M9 8h11v13H9zM5 16H3V3h11v2',
  checkmark: 'M4 12l5 5L20 6',
  doc: 'M5 3h9l5 5v13H5zM14 3v5h5',
  gearshape: 'M4 6h16M4 12h16M4 18h16M8 4v4M16 10v4M10 16v4',
  trash: trashPath,
  paperclip: 'M20 11 11 20a5 5 0 0 1-7-7L14 3a3.5 3.5 0 0 1 5 5L9 18a2 2 0 0 1-3-3l9-9',
  'checkmark.circle': 'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0M7.5 12l3 3 6-6',
  'xmark.circle': 'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0M9 9l6 6m0-6-6 6',
  copy: 'M9 9h10v11H9zM5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1',
}

// The narrow WebView uses a second level in the same flyout, so even a
// minimum-size window can display long labels without clipping a side panel.
const parent = ref(-1)
const rows = computed<MenuItem[]>(() => {
  const group = props.items[parent.value]
  if (!group?.choices) return props.items
  return [{ title: group.title, icon: 'back' }, ...group.choices.map(c => ({ ...c, icon: '' }))]
})
function offset(index: number) {
  return props.items.slice(0, index).reduce((n, row) => n + (row.choices?.length || 1), 0)
}
async function level(index: number) {
  const focus = index < 0 ? parent.value : 1
  parent.value = index
  await nextTick()
  if (!panel.value) return
  position()
  panel.value.querySelectorAll('button')[focus]?.focus()
}
function choose(index: number) {
  if (parent.value >= 0) {
    if (!index) return level(-1)
    return emit('choose', offset(parent.value) + index - 1)
  }
  if (props.items[index].choices) return level(index)
  emit('choose', offset(index))
}
function close() { emit('close') }
// Keep keyboard navigation inside the menu when a live update disables the
// focused command. Don't transfer Enter to a different (possibly destructive) item.
watch(() => props.items, (items, previous) => {
  const el = panel.value
  if (!el || !el.contains(document.activeElement)) return
  const index = Array.from(el.querySelectorAll('button')).findIndex(button => button === document.activeElement)
  if (index >= 0 && (!items[index] || items[index].disabled || items[index].title !== previous[index]?.title)) {
    el.focus({ preventScroll: true })
  }
})
function outside(event: PointerEvent) {
  const node = event.target as Node
  if (!panel.value?.contains(node) && (props.point || !props.anchor.contains(node))) close()
}
function keyboard(event: KeyboardEvent) {
  if (parent.value >= 0 && ['ArrowLeft','Escape'].includes(event.key)) {
    event.preventDefault()
    void level(-1)
    return
  }
  if (event.key === 'ArrowRight' && parent.value < 0) {
    const index = Array.from(panel.value!.querySelectorAll('button')).findIndex(b => b === document.activeElement)
    if (props.items[index]?.choices) {
      event.preventDefault()
      void level(index)
    }
    return
  }
  if (event.key === 'Tab' || event.key === 'Escape') {
    props.anchor.focus({ preventScroll: true })
    close()
    return
  }
  if (!['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(event.key)) return
  event.preventDefault()
  const buttons = Array.from(panel.value!.querySelectorAll<HTMLButtonElement>('button:enabled'))
  if (!buttons.length) return
  const current = buttons.indexOf(document.activeElement as HTMLButtonElement)
  const next = event.key === 'Home' ? 0 : event.key === 'End' || current < 0 && event.key === 'ArrowUp' ? buttons.length - 1
    : (current + (event.key === 'ArrowUp' ? -1 : 1) + buttons.length) % buttons.length
  buttons[next].focus()
}

function position() {
  const el = panel.value!
  el.style.maxHeight = ''
  const bounds = props.point
    ? { top: props.point.y, bottom: props.point.y, right: props.point.x + el.offsetWidth }
    : props.anchor.getBoundingClientRect()
  const below = window.innerHeight - bounds.bottom - 12
  const above = bounds.top - 12
  const up = el.offsetHeight > below && above > below
  el.style.maxHeight = Math.max(80, Math.min(340, up ? above : below)) + 'px'
  el.style.left = Math.max(6, Math.min(bounds.right - el.offsetWidth, window.innerWidth - el.offsetWidth - 6)) + 'px'
  el.style.top = Math.max(6, Math.min(up ? bounds.top - el.offsetHeight - 5 : bounds.bottom + 5, window.innerHeight - el.offsetHeight - 6)) + 'px'
}
onMounted(() => {
  claimFlyout(close)
  position()
  const el = panel.value!
  const first = el.querySelector<HTMLButtonElement>('button:enabled') ?? el
  first.focus({ preventScroll: true })
  document.addEventListener('pointerdown', outside, true)
  window.addEventListener('blur', close)
  window.addEventListener('resize', close)
})
onUnmounted(() => {
  releaseFlyout(close)
  document.removeEventListener('pointerdown', outside, true)
  window.removeEventListener('blur', close)
  window.removeEventListener('resize', close)
})
</script>

<template>
  <div ref="panel" role="menu" class="action-menu" tabindex="-1" :aria-label="anchor.title" @click.stop @keydown="keyboard">
    <template v-for="(item, index) in rows" :key="parent + '-' + index">
      <hr v-if="item.divider" />
      <button role="menuitem" tabindex="-1" :disabled="item.disabled" :title="item.title"
        :class="{ destructive: item.destructive }" :aria-haspopup="item.choices ? 'menu' : undefined" @click="choose(index)">
        <svg v-if="item.icon" width="16" height="16" viewBox="0 0 24 24" aria-hidden="true"><path :d="icons[item.icon]" /></svg>
        <span>{{ item.title }}</span>
        <svg v-if="item.choices" class="trailing" width="14" height="14" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7"/></svg>
        <small v-if="item.shortcut" class="trailing">{{ formatShortcut(item.shortcut, !!anchor.closest('[data-platform=darwin]')) }}</small>
      </button>
    </template>
  </div>
</template>

<style scoped>
.action-menu {
  --wails-draggable: no-drag;
  position: fixed;
  z-index: 6;
  width: max-content;
  min-width: 188px;
  max-width: min(330px, 76vw);
  overflow: auto;
  overscroll-behavior: contain;
  padding: 5px;
  border: 1px solid color-mix(in srgb, var(--text) 15%, transparent);
  border-radius: 15px;
  background: var(--panel);
  box-shadow: inset 0 1px #fff2, 0 10px 30px #0002, 0 2px 6px #0001;
}
@supports (backdrop-filter: blur(1px)) {
  .action-menu {
    background: color-mix(in srgb, var(--panel) 78%, transparent);
    backdrop-filter: blur(24px) saturate(165%);
  }
}
@media (prefers-reduced-transparency: reduce) {
  .action-menu { background: var(--panel); backdrop-filter: none; }
}
button {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 9px;
  min-height: 30px;
  background: transparent;
  border-radius: 9px;
  font-size: 13px;
}
svg { flex: none; fill: none; stroke: currentColor; stroke-width: 1.65; stroke-linejoin: round; stroke-linecap: round; }
.trailing { margin-left:auto; flex:none; }
span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.destructive { color: var(--danger); }
button:hover:not(:disabled), button:focus-visible { background: var(--accent); color: white; outline: none; }
hr { border: 0; height: 1px; background: color-mix(in srgb, var(--text) 14%, transparent); margin: 4px 7px; }
[data-platform='windows'] .action-menu {
  background: var(--flyout-fill, var(--panel));
  border-color: var(--win-ctrl-border);
  backdrop-filter: var(--flyout-filter, none);
  border-radius: 8px;
  padding: 4px;
  box-shadow: var(--win-flyout-shadow);
}
[data-platform='windows'] button { border-radius: 4px; min-height: 32px; font-size: 14px; line-height: 20px; padding: 4px 10px; }
[data-platform='windows'] button:is(:hover, :focus-visible):not(:disabled) {
  background: color-mix(in srgb, var(--text) 8%, transparent);
  color: var(--text);
}
[data-platform='windows'] button.destructive:not(:disabled) { color: var(--danger); }
[data-platform='windows'] button:focus-visible { outline: 1px solid currentColor; outline-offset: -1px; }
@media (prefers-reduced-motion: no-preference) {
  [data-platform='windows'] .action-menu {
    animation: win-flyout-in 120ms cubic-bezier(0.1, 0.9, 0.2, 1);
  }
}
@keyframes win-flyout-in {
  from { opacity: 0; transform: translateY(-4px) scale(0.985); }
  to { opacity: 1; transform: none; }
}
@media (forced-colors: active) {
  [data-platform='windows'] .action-menu { border-color: CanvasText; background: Canvas; }
  [data-platform='windows'] hr { border-top: 1px solid CanvasText; }
  [data-platform='windows'] button:is(:hover, :focus-visible):not(:disabled) {
    outline: 2px solid Highlight;
    outline-offset: -2px;
  }
}
</style>
