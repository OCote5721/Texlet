<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { DesktopService, type HistoryItem, type HistoryPage } from '../bridge'
import { previewPaper } from '../zoom'
import { trashPath } from '../components/actionIcons'
import WarningDialog from '../components/WarningDialog.vue'

const props = defineProps<{ mode: string; platform: string }>()
const library = ref(false)
const folder = ref('')
const moving = ref('')
const destination = ref('')
const saved = ref('')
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
const deleting = shallowRef<{ title: string; message: string; run: () => Promise<void> }>()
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
    const list = library.value
      ? await DesktopService.LibraryPage(query.value, folder.value, offset.value)
      : await DesktopService.HistoryPage(query.value, '', offset.value)
    if (current !== generation) return
    if (library.value && folder.value && !list.folders?.includes(folder.value)) {
      folder.value = ''
      return
    }
    if (!list.items?.length && offset.value) {
      offset.value = 0
      return refresh()
    }
    if (!list.items?.some(row => row.formulaID === expanded.value)) expanded.value = ''
    const details = expanded.value
      ? await DesktopService.HistoryPage('', expanded.value, versionOffset.value) : undefined
    if (current !== generation) return
    if (details && !details.items?.length && versionOffset.value) {
      versionOffset.value = 0
      return refresh()
    }
    groups.value = list
    versions.value = details
    error.value = ''
  } catch (e) {
    if (current === generation) error.value = String(e)
  }
}

watch([query, library, folder], () => {
  moving.value = ''
  saved.value = ''
  scroll.value?.scrollTo(0, 0)
  ++generation
  offset.value = 0
  expanded.value = ''
  clearTimeout(timer)
  timer = window.setTimeout(refresh, 140)
})
function switchTab(value: boolean) {
  if (library.value === value) return
  library.value = value
  folder.value = query.value = ''
  groups.value = versions.value = undefined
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
      title: '移出收藏库？', message: '保留历史记录和已导出的文件。',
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
    message: '所有公式的全部版本都将从本机删除，包括未显示的记录。此操作无法撤销。',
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
function organize(item: HistoryItem) {
  if (!library.value) {
    void perform(async () => {
      await DesktopService.FavoriteVersion(item.id)
      saved.value = item.id
      clearTimeout(feedbackTimer)
      feedbackTimer = window.setTimeout(() => { saved.value = '' }, 1800)
      await refresh()
    })
    return
  }
  moving.value = moving.value === item.id ? '' : item.id
  destination.value = item.folder ?? ''
}
function moveToFolder() {
  const id = moving.value
  if (!id) return
  void perform(async () => {
    await DesktopService.MoveFavorite(id, destination.value)
    moving.value = ''
    await refresh()
  })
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
  moving.value = saved.value = ''
  ++generation
  clearTimeout(timer)
  groups.value = versions.value = undefined
  deleting.value = undefined
}
const offOpen = Events.On('history:open', open)
const offClose = Events.On('history:closed', close)
const offUpdate = Events.On('history:changed', () => { void refresh() })
// The initial open event can arrive before the WebView has mounted.
onMounted(async () => {
  if (await Window.IsFocused() && !opened) open()
})
onUnmounted(() => { close(); offOpen(); offClose(); offUpdate() })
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
        <input ref="search" type="search" v-model="query" placeholder="搜索公式源码" aria-label="搜索公式源码"
          @keydown.esc="query=''" />
      </label>
      <select v-if="library" v-model="folder" aria-label="按文件夹显示">
        <option value="">全部收藏</option>
        <option v-for="name in groups?.folders" :key="name" :value="name">{{ name }}</option>
      </select>
      <button v-else :disabled="busy || (!groups?.total && !query && !groups?.skipped)" @click="clearAll">清空全部…</button>
    </header>
    <p v-if="error" role="alert" class="error">{{ error }} <button @click="refresh">重试</button></p>
    <p v-if="groups?.skipped" role="alert">已跳过 {{ groups.skipped }} 条无法读取的记录。</p>
    <p v-if="!library && mode==='off'">已停止记录，可在「设置 → 历史」重新开启。</p>
    <div ref="scroll" class="scroll-pane" :aria-label="library ? '公式收藏' : '公式历史'">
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
        <article v-for="item in rows(group)" :key="item.id" @dblclick="restore(item)">
          <div class="thumb" :class="{ draggable: platform==='darwin' }"
            :title="platform==='darwin' ? '拖出' + (item.vector ? ' PDF' : item.preview ? ' PNG 预览图' : ' LaTeX 正文') : undefined"
            @pointerdown="beginDrag" @pointermove="drag($event,item)" @lostpointercapture="start=undefined" :style="{background:previewPaper('#ededeb',item.color).color}">
            <img v-if="item.preview" draggable="false" :src="'data:image/png;base64,'+item.preview" alt="公式预览">
            <span v-else :style="{color:item.color}">{{ item.body }}</span>
          </div>
          <div class="info">
            <code :title="item.body">{{ item.body }}</code>
            <span><i :style="{background:item.color}" :title="item.color"></i>{{ item.mode }} · {{ item.size }} pt</span>
            <span v-if="library" :title="item.folder">{{ item.folder || '未分类' }}</span>
            <time v-else>{{ format.format(item.used) }}</time>
          </div>
          <button class="organize" :disabled="busy" :class="{ saved: saved===item.id }"
            :title="library ? '移动到文件夹' : saved===item.id ? '已加入收藏库' : '加入收藏库'"
            :aria-label="library ? '移动到文件夹' : '加入收藏库'" @dblclick.stop @click="organize(item)">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path v-if="library" d="M2 5h7l2 2h11v12H2z"/>
              <path v-else d="M12 3l2.8 5.8 6.4.9-4.6 4.5 1.1 6.4-5.7-3-5.7 3 1.1-6.4-4.6-4.5 6.4-.9Z"/>
            </svg>
          </button>
          <button class="restore" title="在新窗口恢复，不自动编译" :disabled="busy" @dblclick.stop @click="restore(item)">恢复</button>
          <button class="trash" :aria-label="library ? '移出收藏库' : '删除此版本'" :title="library ? '移出收藏库' : '删除此版本'" @dblclick.stop @click="remove(item,false)">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="trashPath"/></svg>
          </button>
        </article>
        <form v-if="library && moving===group.id" @submit.prevent="moveToFolder" @keydown.esc.stop="moving=''">
          <select v-model="destination" aria-label="已有文件夹">
            <option value="">未分类</option>
            <option v-for="name in groups?.folders" :key="name" :value="name">{{ name }}</option>
          </select>
          <input v-model="destination" maxlength="48" aria-label="文件夹名称" placeholder="或输入新文件夹名">
          <button type="button" @click="moving=''">取消</button><button :disabled="busy">移动</button>
        </form>
        <nav v-if="group.formulaID===expanded && versions && versions.total>20">
          <button :disabled="!versionOffset" @click="nextPage(-20,true)">较新版本</button>
          <span>{{ versionOffset+1 }}–{{ versionOffset+(versions.items?.length ?? 0) }} / {{ versions.total }}</span>
          <button :disabled="versionOffset+20>=versions.total" @click="nextPage(20,true)">较早版本</button>
        </nav>
      </section>
    </div>
    <footer>
      <span role="status">{{ saved ? '已加入收藏库' : (groups?.total ?? 0) + ' ' + subtitle + ' · 恢复到新窗口' }}</span>
      <nav v-if="groups && groups.total>20">
        <button :disabled="!offset" @click="nextPage(-20)">上一页</button>
        <button :disabled="offset+20>=groups.total" @click="nextPage(20)">下一页</button>
      </nav>
    </footer>
    <WarningDialog v-if="deleting" :platform="platform" :title="deleting.title"
      :message="deleting.message" :confirm-label="library ? '移出' : '删除'" @cancel="deleting=undefined" @confirm="confirm"/>
  </main>
</template>

<style scoped>
.tabs { margin: 0 auto 12px; padding: 2px; border-radius: 8px; background: var(--panel); gap: 2px; }
.tabs button { background: transparent; border: 0; box-shadow: none; min-width: 92px; height: 25px; border-radius: 6px; }
.tabs button[aria-pressed=true] { background: var(--surface); box-shadow: 0 1px 3px #0002; color: var(--accent); }
.organize { display: grid; place-items: center; color: var(--muted); padding: 3px; background: transparent; border: none; box-shadow: none; }
.organize:hover, .organize.saved { color: var(--accent); }
.saved svg { fill: currentColor; }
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
.group button, .trash { color: var(--muted); font-size: 12px; background: transparent; padding: 2px 4px; }
.fold svg { width: 12px; transition: transform .12s; }
.fold[aria-expanded=true] svg { transform: rotate(90deg); }
.trash { display: grid; place-items: center; }
.trash:hover, .link:hover { color: var(--danger); }
.fold:hover { color: var(--accent); }
.empty { height: 100%; text-align: center; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 8px; }
.empty svg { width: 32px; height: 32px; stroke-width: 1.2; }
.empty strong { color: var(--text); font-size: 14px; }
footer { min-height: 28px; margin-top: 4px; }
nav { font-size: 12px; padding: 5px 10px; }
</style>
