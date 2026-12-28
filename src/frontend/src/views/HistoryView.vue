<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, shallowRef, watch } from 'vue'
import { Events, Window } from '@wailsio/runtime'
import { DesktopService, type HistoryItem, type HistoryPage } from '../bridge'
import { previewPaper } from '../zoom'
import { trashPath } from '../components/actionIcons'
import WarningDialog from '../components/WarningDialog.vue'

defineProps<{ mode: string; platform: string }>()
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
const subtitle = computed(() => query.value.trim() ? '组匹配' : '组公式')
let opened = false
let generation = 0
let timer: number | undefined

async function refresh() {
  if (!opened) return
  const current = ++generation
  try {
    const list = await DesktopService.HistoryPage(query.value, '', offset.value)
    if (current !== generation) return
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

watch(query, () => {
  ++generation
  offset.value = 0
  expanded.value = ''
  clearTimeout(timer)
  timer = window.setTimeout(refresh, 140)
})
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
  const many = group && row.count > 1
  deleting.value = {
    title: many ? '删除这组公式？' : '删除此版本？',
    message: many ? '将删除此公式的全部 ' + row.count + ' 个版本，无法撤销。' : '只删除本机历史记录，已导出的 PDF 和当前草稿保持不变。',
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
  void perform(() => DesktopService.RestoreVersion(row.id))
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
    <header>
      <label>
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7"/><path d="m15 15 6 6"/></svg>
        <input ref="search" type="search" v-model="query" placeholder="搜索公式源码" aria-label="搜索公式源码"
          @keydown.esc="query=''" />
      </label>
      <button :disabled="busy || (!groups?.total && !query && !groups?.skipped)" @click="clearAll">清空全部…</button>
    </header>
    <p v-if="error" role="alert" class="error">{{ error }} <button @click="refresh">重试</button></p>
    <p v-if="groups?.skipped" role="alert">已跳过 {{ groups.skipped }} 条无法读取的记录。</p>
    <p v-if="mode==='off'">已停止记录，可在「设置 → 历史」重新开启。</p>
    <div ref="scroll" class="scroll-pane" aria-label="公式历史">
      <div v-if="groups && !groups.total" class="empty">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 6v6l4 2"/></svg>
        <strong>{{ query ? '未找到匹配的公式' : '还没有历史记录' }}</strong>
        <span v-if="query">试试更短的命令或片段。</span>
        <span v-else-if="mode==='smart'">复制、拖出或保存 PDF 后，公式会出现在这里。</span>
        <span v-else-if="mode==='all'">编译成功后，公式会出现在这里。</span>
      </div>
      <section v-for="group in groups?.items" :key="group.formulaID">
        <div v-if="group.count>1 || expanded===group.formulaID" class="group">
          <button class="fold" :aria-expanded="group.formulaID===expanded" @click="toggle(group)">
            <svg viewBox="0 0 16 16" aria-hidden="true"><path d="m6 3 5 5-5 5"/></svg>
            {{ group.count }} 个版本
          </button>
          <button class="link" @click="remove(group,true)">删除整组…</button>
        </div>
        <article v-for="item in rows(group)" :key="item.id" @dblclick="restore(item)">
          <div class="thumb" :style="{background:previewPaper('#ededeb',item.color).color}">
            <img v-if="item.preview" draggable="false" :src="'data:image/png;base64,'+item.preview" alt="公式预览">
            <span v-else :style="{color:item.color}">{{ item.body }}</span>
          </div>
          <div class="info">
            <code :title="item.body">{{ item.body }}</code>
            <span><i :style="{background:item.color}" :title="item.color"></i>{{ item.mode }} · {{ item.size }} pt</span>
            <time>{{ format.format(item.used) }}</time>
          </div>
          <button class="restore" title="在新窗口恢复，不自动编译" :disabled="busy" @dblclick.stop @click="restore(item)">恢复</button>
          <button class="trash" aria-label="删除此版本" title="删除此版本" @dblclick.stop @click="remove(item,false)">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="trashPath"/></svg>
          </button>
        </article>
        <nav v-if="group.formulaID===expanded && versions && versions.total>20">
          <button :disabled="!versionOffset" @click="nextPage(-20,true)">较新版本</button>
          <span>{{ versionOffset+1 }}–{{ versionOffset+(versions.items?.length ?? 0) }} / {{ versions.total }}</span>
          <button :disabled="versionOffset+20>=versions.total" @click="nextPage(20,true)">较早版本</button>
        </nav>
      </section>
    </div>
    <footer>
      <span>{{ groups?.total ?? 0 }} {{ subtitle }} · 恢复到新窗口</span>
      <nav v-if="groups && groups.total>20">
        <button :disabled="!offset" @click="nextPage(-20)">上一页</button>
        <button :disabled="offset+20>=groups.total" @click="nextPage(20)">下一页</button>
      </nav>
    </footer>
    <WarningDialog v-if="deleting" :platform="platform" :title="deleting.title"
      :message="deleting.message" confirm-label="删除" @cancel="deleting=undefined" @confirm="confirm"/>
  </main>
</template>

<style scoped>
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
