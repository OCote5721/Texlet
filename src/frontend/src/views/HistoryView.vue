<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { DesktopService, type HistoryItem, type HistoryPage } from '../bridge'
import { previewPaper } from '../zoom'
import ActionMenu from '../components/ActionMenu.vue'
import WarningDialog from '../components/WarningDialog.vue'

const props = defineProps<{ mode: string; platform: string }>()
const library = ref(false)
const folder = ref('')
const moving = ref('')
const destination = ref('')
const title = ref('')
const newFolder = ref('')
const renaming = ref(false)
const folderName = ref('')
const selected = ref('')
const notice = ref('')
const mac = computed(() => props.platform === 'darwin')
const unfiled = '\u0000'
const create = '\u0001'
const namedFolder = computed(() => library.value && folder.value !== '' && folder.value !== unfiled)
let feedbackTimer: number | undefined
const search = ref<HTMLInputElement>()
const query = ref('')
const offset = ref(0)
const expanded = ref('')
const versionOffset = ref(0)
const groups = shallowRef<HistoryPage>()
const versions = shallowRef<HistoryPage>()
const error = ref('')
const busy = ref(false)
const deleting = shallowRef<{ title: string; message: string; label?: string; run: () => Promise<void> }>()
const format = new Intl.DateTimeFormat('zh-CN', {
  month: 'numeric', day: 'numeric', year: 'numeric', hour: '2-digit', minute: '2-digit',
})
const subtitle = computed(() => library.value ? '条收藏' : query.value.trim() ? '组匹配' : '组公式')
let opened = false
let generation = 0
let timer: number | undefined

async function refresh() {
  if (!opened) return
  const current = ++generation
  try {
    const list = library.value && folder.value === unfiled
      ? await DesktopService.UnfiledPage(query.value, offset.value)
      : library.value ? await DesktopService.LibraryPage(query.value, folder.value, offset.value)
      : await DesktopService.HistoryPage(query.value, '', offset.value)
    if (current !== generation) return
    if (namedFolder.value && !list.folders?.includes(folder.value)) {
      folder.value = ''
      return
    }
    if (!list.items?.length && offset.value) {
      offset.value = 0
      return refresh()
    }
    if (!list.items?.some(row => row.formulaID === expanded.value)) expanded.value = ''
    const details = expanded.value
      ? await DesktopService.HistoryPage(query.value, expanded.value, versionOffset.value) : undefined
    if (current !== generation) return
    if (details && !details.items?.length && versionOffset.value) {
      versionOffset.value = 0
      return refresh()
    }
    pending.value = false
    groups.value = list
    versions.value = details
    error.value = ''
  } catch (e) {
    if (current === generation) {
      if (pending.value) groups.value = versions.value = undefined
      pending.value = false
      error.value = String(e)
    }
  }
}

function resetList() {
  moving.value = notice.value = selected.value = expanded.value = ''
  renaming.value = false
  scroll.value?.scrollTo(0, 0)
  ++generation
  offset.value = 0
  clearTimeout(timer)
}
// Only typing is debounced. Keep the last list until a new tab is ready.
const pending = ref(false)
watch([query, library, folder], ([, tab, filter], [, oldTab, oldFilter]) => {
  resetList()
  if (tab === oldTab && filter === oldFilter) {
    timer = window.setTimeout(refresh, 140)
  } else {
    pending.value = true
    void refresh()
  }
})
function switchTab(value: boolean) {
  if (library.value === value) return
  library.value = value
  folder.value = query.value = ''
  deleting.value = undefined
}
function toggle(row: HistoryItem) {
  expanded.value = expanded.value === row.formulaID ? '' : row.formulaID
  versions.value = undefined
  versionOffset.value = 0
  void refresh()
}
const scroll = ref<HTMLElement>()
function nextPage(step: number, detail = false) {
  if (detail) versionOffset.value += step
  else {
    offset.value += step
    expanded.value = ''
    scroll.value?.scrollTo(0, 0)
  }
  void refresh()
}
function remove(row: HistoryItem, group: boolean) {
  if (library.value) {
    deleting.value = {
      label: '移出', title: '移出收藏库？', message: '保留历史记录和已导出的文件。',
      run: () => DesktopService.RemoveFavorite(row.id),
    }
    return
  }
  const many = group && row.count > 1
  deleting.value = {
    title: many ? '删除这组公式？' : '删除此版本？',
    message: many ? '将删除此公式的全部 ' + row.count + ' 个版本，无法撤销。' : '只删除本机历史记录，已导出的文件和当前草稿保持不变。',
    run: () => DesktopService.DeleteHistory(group ? row.formulaID : row.id, group),
  }
}
function clearAll() {
  deleting.value = {
    title: '清空全部历史记录？',
    message: '将删除所有历史版本，保留收藏和旧版迁移备份。此操作无法撤销。',
    run: () => DesktopService.ClearHistory(),
  }
}
async function perform(run: () => Promise<void>) {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try { await run() } catch (e) { error.value = String(e) }
  finally { busy.value = false }
}
function confirm() {
  const action = deleting.value
  deleting.value = undefined
  if (action) void perform(action.run)
}
function restore(row: HistoryItem) {
  void perform(() => library.value ? DesktopService.RestoreFavorite(row.id) : DesktopService.RestoreVersion(row.id))
}
function inform(text: string) {
  notice.value = text
  clearTimeout(feedbackTimer)
  feedbackTimer = window.setTimeout(() => { notice.value = '' }, 1800)
}
function organize(item: HistoryItem) {
  if (!library.value) {
    if (item.favoriteID) {
      const id = item.favoriteID
      deleting.value = { title: '取消收藏？', label: '取消收藏', message: '历史记录中的所有版本都会保留。',
        run: () => DesktopService.RemoveFavorite(id) }
    } else {
      void perform(async () => {
        await DesktopService.FavoriteVersion(item.id)
        inform('已加入收藏库')
      })
    }
    return
  }
  moving.value = moving.value === item.id ? '' : item.id
  title.value = item.name ?? ''
  destination.value = item.folder ?? ''
  newFolder.value = ''
}
function editFavorite() {
  const id = moving.value
  const target = destination.value === create ? newFolder.value.trim() : destination.value
  if (!id || (destination.value === create && !target)) return
  void perform(async () => {
    await DesktopService.EditFavorite(id, title.value.trim(), target)
    moving.value = ''
  })
}
function renameFolder() {
  const name = folderName.value.trim()
  if (!name || !namedFolder.value) return
  void perform(async () => {
    await DesktopService.RenameFolder(folder.value, name)
    renaming.value = false
    folder.value = name
  })
}
function dissolve() {
  const name = folder.value
  deleting.value = { title: '删除文件夹「' + name + '」？', message: '其中的公式将移至未分类，仍然保留在收藏库。',
    run: async () => {
      await DesktopService.RenameFolder(name, '')
      folder.value = unfiled
    } }
}
function kind(item: HistoryItem) {
  return item.vector ? (item.outlined ? '轮廓 PDF' : '普通 PDF') : item.preview ? 'PNG 缩略图' : 'LaTeX 正文'
}
function copyItem(item: HistoryItem) {
  void perform(async () => {
    await DesktopService.CopyStored(item.id, library.value)
    inform('已复制' + kind(item))
  })
}
function copySelection(e: KeyboardEvent | ClipboardEvent) {
  if (!mac.value || e.defaultPrevented || deleting.value || moving.value || renaming.value || pending.value) return
  if (e instanceof KeyboardEvent && (!e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.key.toLowerCase() !== 'c')) return
  if (document.activeElement?.matches('input, textarea, select, [contenteditable=true]') || window.getSelection()?.toString()) return
  const item = groups.value?.items?.flatMap(rows).find(i => i.id === selected.value)
  if (!item) return
  e.preventDefault()
  copyItem(item)
}
type Option = { title: string; icon: string; divider: boolean; disabled: boolean; shortcut?: string; destructive?: boolean }
const popup = shallowRef<{ anchor: HTMLElement; point: { x: number; y: number }; items: Option[]; run: (() => void)[] }>()
function choose(index: number) {
  const run = popup.value?.run[index]
  popup.value = undefined
  run?.()
}
async function menu(e: MouseEvent, item: HistoryItem, more = false) {
  if (busy.value) return
  selected.value = item.id
  const anchor = e.currentTarget as HTMLElement
  const bounds = anchor.getBoundingClientRect()
  const point = more ? { x: bounds.right, y: bounds.bottom } : { x: e.clientX, y: e.clientY }
  const items: Option[] = []
  const run: (() => void)[] = []
  function add(label: string, icon: string, fn: () => void, destructive = false, shortcut = '') {
    items.push({ title: label, icon, disabled: false, destructive, divider: destructive, shortcut })
    run.push(fn)
  }
  if (mac.value) add('复制' + kind(item), 'doc.on.doc', () => copyItem(item), false, 'c')
  add('在新窗口恢复', 'doc', () => restore(item))
  if (library.value) add('编辑名称与文件夹…', 'folder', () => organize(item))
  else add(item.favoriteID ? '取消收藏…' : '加入收藏库', 'star', () => organize(item))
  add(library.value ? '移出收藏库…' : '删除此版本…', 'trash', () => remove(item, false), true)
  if (mac.value) {
    const index = await DesktopService.OpenActionMenu(0, point.x, more ? bounds.top : point.y, point.y, items).catch(() => -2)
    if (index !== -2) { run[index]?.(); return }
  }
  popup.value = { anchor, items, run, point }
}
let start: { id: number; x: number; y: number } | undefined
function beginDrag(e: PointerEvent) {
  if (props.platform !== 'darwin' || e.button || e.ctrlKey || busy.value) return
  const target = e.currentTarget as HTMLElement
  target.setPointerCapture(e.pointerId)
  start = { id: e.pointerId, x: e.clientX, y: e.clientY }
}
function drag(e: PointerEvent, row: HistoryItem) {
  if (!start || start.id !== e.pointerId || !(e.buttons & 1)) return
  if (Math.hypot(e.clientX - start.x, e.clientY - start.y) < 4) return
  start = undefined
  const target = e.currentTarget as HTMLElement
  target.releasePointerCapture(e.pointerId)
  void perform(() => DesktopService.DragStored(row.id, library.value))
}
function rows(group: HistoryItem) {
  return group.formulaID === expanded.value && versions.value?.items ? versions.value.items : [group]
}
function open() {
  opened = true
  void refresh()
  search.value?.select()
}
function close() {
  opened = false
  clearTimeout(feedbackTimer)
  popup.value = undefined
  moving.value = selected.value = notice.value = ''
  ++generation
  clearTimeout(timer)
  groups.value = versions.value = undefined
  deleting.value = undefined
}
const offOpen = Events.On('history:open', open)
const offClose = Events.On('history:closed', close)
const offUpdate = Events.On('history:changed', () => {
  clearTimeout(timer)
  if (opened) timer = window.setTimeout(refresh, 0)
})
// The initial open event can arrive before the WebView has mounted.
onMounted(async () => {
  window.addEventListener('keydown', copySelection)
  window.addEventListener('copy', copySelection)
  if (await Window.IsFocused() && !opened) open()
})
onUnmounted(() => {
  window.removeEventListener('keydown', copySelection)
  window.removeEventListener('copy', copySelection)
  close(); offOpen(); offClose(); offUpdate() })
</script>

<template>
  <main class="history">
    <nav class="tabs" aria-label="公式管理">
      <button :aria-pressed="!library" @click="switchTab(false)">历史记录</button>
      <button :aria-pressed="library" @click="switchTab(true)">收藏库</button>
    </nav>
    <header>
      <label>
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg>
        <input ref="search" type="search" v-model="query" :placeholder="library ? '搜索名称、正文、导言区' : '搜索正文、导言区'" aria-label="搜索公式"
          @keydown.esc="query=''" />
      </label>
      <select v-if="library" v-model="folder" aria-label="按文件夹显示">
        <option value="">全部收藏</option>
        <option :value="unfiled">未分类</option>
        <option v-for="name in groups?.folders" :key="name" :value="name">{{ name }}</option>
      </select>
      <button v-else :disabled="busy || (!groups?.total && !query && !groups?.skipped)" @click="clearAll">清空全部…</button>
    </header>
    <div v-if="namedFolder" class="folder-tools">
      <form v-if="renaming" @submit.prevent="renameFolder" @keydown.esc.stop="renaming=false">
        <input v-model="folderName" aria-label="新文件夹名称" maxlength="48">
        <button type="button" @click="renaming=false">取消</button>
        <button :disabled="busy || !folderName.trim()">保存</button>
      </form>
      <template v-else>
        <button @click="folderName=folder; renaming=true">重命名文件夹…</button>
        <button @click="dissolve">删除文件夹…</button>
      </template>
    </div>
    <p v-if="error" role="alert" class="error">{{ error }} <button @click="refresh">重试</button></p>
    <p v-if="groups?.skipped" role="alert">已跳过 {{ groups.skipped }} 条无法读取的记录。</p>
    <p v-if="!library && mode==='off'">已停止记录，可在「设置 → 历史」重新开启。</p>
    <div ref="scroll" class="scroll-pane" :inert="pending" :aria-busy="pending" :aria-label="library ? '公式收藏' : '公式历史'">
      <div v-if="groups && !groups.total" class="empty">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 6v6l4 2"/></svg>
        <strong>{{ query ? '未找到匹配的公式' : library ? '还没有收藏' : '还没有历史记录' }}</strong>
        <span v-if="query">试试更短的命令或片段。</span>
        <span v-else-if="library">右键点击公式预览，或点击历史记录中的星标。</span>
        <span v-else-if="mode==='smart'">复制、拖出或保存文件后，公式会出现在这里。</span>
        <span v-else-if="mode==='all'">编译成功后，公式会出现在这里。</span>
      </div>
      <section v-for="group in groups?.items" :key="group.id">
        <div v-if="group.count>1 || expanded===group.formulaID" class="group">
          <button class="fold" :aria-expanded="group.formulaID===expanded" @click="toggle(group)">
            <svg viewBox="0 0 16 16" aria-hidden="true"><path d="m6 3 5 5-5 5"/></svg>
            {{ group.count }} 个版本
          </button>
          <button class="link" @click="remove(group,true)">删除整组…</button>
        </div>
        <article v-for="item in rows(group)" :key="item.id" tabindex="0"
          :class="{ selected: selected===item.id, hit: expanded===group.formulaID && item.matched }"
          @focus="selected=item.id" @pointerdown="selected=item.id" @keydown.enter.self.prevent="restore(item)"
          @dblclick="restore(item)" @contextmenu.prevent="menu($event,item)">

          <div class="thumb" :class="{ draggable: platform==='darwin' }"
            :title="mac ? '拖出' + kind(item) : kind(item)"
            @pointerdown="beginDrag" @pointermove="drag($event,item)" @lostpointercapture="start=undefined" :style="{background:previewPaper('#ededeb',item.color).color}">
            <img v-if="item.preview" draggable="false" :src="'data:image/png;base64,'+item.preview" alt="公式预览">
            <span v-else :style="{color:item.color}">{{ item.body }}</span>
          </div>
          <div class="info">
            <strong v-if="item.name" :title="item.name">{{ item.name }}</strong>
            <code :title="item.body">{{ item.body }}</code>
            <span v-if="item.preambleHint" :title="item.preambleHint">导言 · {{ item.preambleHint }}</span>
            <span><i :style="{background:item.color}" :title="item.color"></i>{{ item.mode }} · {{ item.size }} pt · {{ kind(item) }}</span>
            <span v-if="library" :title="item.folder">{{ item.folder || '未分类' }}</span>
            <time v-else>{{ format.format(item.used) }}</time>
          </div>
          <button class="organize" :disabled="busy" :class="{ saved: !!item.favoriteID }"
            :title="library ? '编辑名称与文件夹' : item.favoriteID ? '取消收藏' : '加入收藏库'"
            :aria-label="library ? '编辑名称与文件夹' : item.favoriteID ? '取消收藏' : '加入收藏库'" @dblclick.stop @click="organize(item)">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path v-if="library" d="M2 5h7l2 2h11v12H2z"/>
              <path v-else d="M12 3l2.8 5.8 6.4.9-4.6 4.5 1.1 6.4-5.7-3-5.7 3 1.1-6.4-4.6-4.5 6.4-.9Z"/>
            </svg>
          </button>
          <button class="more" title="更多操作" aria-label="更多操作" :disabled="busy"
            @dblclick.stop @click="menu($event,item,true)">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h.1M12 12h.1M19 12h.1" stroke-width="4" stroke-linecap="round"/></svg>
          </button>
        </article>
        <form v-if="library && moving===group.id" class="edit" @submit.prevent="editFavorite" @keydown.esc.stop="moving=''">
          <input v-model="title" maxlength="80" aria-label="收藏名称" placeholder="收藏名称（留空显示正文）">
          <div>
            <select v-model="destination" aria-label="目标文件夹">
              <option value="">未分类</option>
              <option v-for="name in groups?.folders" :key="name" :value="name">{{ name }}</option>
              <option :value="create">新建文件夹…</option>
            </select>
            <input v-if="destination===create" v-model="newFolder" maxlength="48" aria-label="新文件夹名" placeholder="新文件夹名">
            <button type="button" @click="moving=''">取消</button>
            <button :disabled="busy || (destination===create && !newFolder.trim())">保存</button>
          </div>
        </form>
        <nav v-if="group.formulaID===expanded && versions && versions.total>20">
          <button :disabled="!versionOffset" @click="nextPage(-20,true)">较新版本</button>
          <span>{{ versionOffset+1 }}–{{ versionOffset+(versions.items?.length ?? 0) }} / {{ versions.total }}</span>
          <button :disabled="versionOffset+20>=versions.total" @click="nextPage(20,true)">较早版本</button>
        </nav>
      </section>
    </div>
    <footer>
      <span role="status">{{ notice || (groups?.total ?? 0) + ' ' + subtitle + ' · 双击恢复' }}</span>
      <nav v-if="groups && groups.total>20">
        <button :disabled="!offset" @click="nextPage(-20)">上一页</button>
        <button :disabled="offset+20>=groups.total" @click="nextPage(20)">下一页</button>
      </nav>
    </footer>
    <ActionMenu v-if="popup" :anchor="popup.anchor" :point="popup.point" :items="popup.items"
      @choose="choose" @close="popup=undefined"/>
    <WarningDialog v-if="deleting" :platform="platform" :title="deleting.title"
      :message="deleting.message" :confirm-label="deleting.label || '删除'" @cancel="deleting=undefined" @confirm="confirm"/>
  </main>
</template>

<style scoped>
.tabs { margin: 0 auto 12px; padding: 2px; border-radius: 8px; background: var(--panel); gap: 2px; }
.tabs button { background: transparent; border: 0; box-shadow: none; min-width: 92px; height: 25px; border-radius: 6px; }
.tabs button[aria-pressed=true] { background: var(--surface); box-shadow: 0 1px 3px #0002; color: var(--accent); }
.more, .organize { display: grid; place-items: center; color: var(--muted); padding: 3px; background: transparent; border: none; box-shadow: none; }
.more:hover, .organize:hover, .organize.saved { color: var(--accent); }
.saved svg { fill: currentColor; }
article { border-radius: 9px; cursor: default; }
article.selected { background: color-mix(in srgb, var(--accent) 10%, transparent); box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--accent) 35%, transparent); }
.hit .info code { color: var(--accent); }
.info strong { font-size: 13px; }
.folder-tools { display: flex; align-items: center; justify-content: flex-end; gap: 6px; margin: 0 16px 9px; }
.folder-tools > button { font-size: 12px; }
.folder-tools form { flex: 1; padding: 0; }
.edit { flex-direction: column; }
.edit div { display: flex; justify-content: flex-end; gap: 6px; }
.edit select { margin-right: auto; }
.draggable { cursor: grab; user-select: none; -webkit-user-select: none; }
form { display: flex; padding: 0 10px 10px; gap: 6px; }
form input { flex: 1; min-width: 0; }
select { max-width: 32%; min-width: 0; color: var(--text); background: var(--surface); border-radius: 6px; border: 1px solid var(--border); }
.history { flex: 1; min-height: 0; display: flex; flex-direction: column; padding: 14px 0 9px; }
header, footer, article, .group, nav, label, .fold { display: flex; align-items: center; gap: 8px; }
header, footer, .group, nav { justify-content: space-between; }
header, footer, p { margin: 0 16px; }
header { margin-bottom: 12px; }
label { flex: 1; min-width: 0; position: relative; }
label svg { position: absolute; left: 8px; color: var(--muted); pointer-events: none; }
label input { width: 100%; min-width: 0; height: 28px; padding-left: 30px; }
svg { width: 16px; height: 16px; fill: none; stroke: currentColor; stroke-width: 1.7; stroke-linecap: round; stroke-linejoin: round; }
p, footer, time, .info span, .empty { color: var(--muted); font-size: 12px; }
p { padding-bottom: 9px; }
p[role=alert] { color: var(--error-text); }
.scroll-pane { flex: 1; padding: 0 15px; }
section { background: var(--panel); border-radius: 11px; margin-bottom: 9px; }
article { min-height: 86px; padding: 10px; }
article + article { border-top: 1px solid var(--divider); }
.thumb { display: grid; place-items: center; flex: none; width: clamp(82px, 26vw, 150px); height: 66px; padding: 6px; border-radius: 6px; overflow: hidden; }
.thumb img { width: 100%; height: 54px; object-fit: contain; }
.info { flex: 1; min-width: 0; display: grid; gap: 4px; }
.info > * { text-overflow: ellipsis; white-space: nowrap; overflow: hidden; }
code { font: 13px 'JetBrains Mono NL', ui-monospace, monospace; user-select: text; -webkit-user-select: text; }
.info i { display: inline-block; width: 9px; height: 9px; border-radius: 50%; margin-right: 4px; box-shadow: 0 0 0 1px var(--border); }
.group { margin: 0 10px; border-bottom: 1px solid var(--divider); padding: 3px 0; }
.group button { color: var(--muted); font-size: 12px; background: transparent; padding: 2px 4px; }
.fold svg { width: 12px; transition: transform .12s; }
.fold[aria-expanded=true] svg { transform: rotate(90deg); }
.trash { display: grid; place-items: center; }
.link:hover { color: var(--danger); }
.fold:hover { color: var(--accent); }
.empty { height: 100%; text-align: center; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; }
.empty svg { width: 32px; height: 32px; stroke-width: 1.2; }
.empty strong { color: var(--text); font-size: 14px; }
footer { min-height: 28px; margin-top: 4px; }
nav { font-size: 12px; padding: 5px 10px; }
</style>
