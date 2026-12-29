import { computed, ref, shallowRef, watch, type Ref } from 'vue'
import type { CompileRequest, CompileResult } from './bridge'

type Draft = Omit<CompileRequest, 'revision' | 'retain'>
export type Preview = CompileResult & { color: string; body: string; mode: string; originalFormat?: string; mathML?: string; mathSize?: number }
export type ImportedImage = CompileResult & { originalFormat: string; mathML?: string }
type Compiler = {
  ReleaseImports?(ids: number[]): Promise<void>
  Compile(input: CompileRequest): Promise<CompileResult>
  CancelCompile(): Promise<void>
}

export function useCompilation(draft: Ref<Draft>, desktop: Compiler) {
  const busy = ref(false)
  const cancelling = ref(false)
  const revision = ref(0)
  const preview = shallowRef<Preview>()
  const failure = shallowRef<Pick<CompileResult, 'message' | 'section' | 'line' | 'log' | 'revision'>>()
  const stale = computed(() => !!preview.value && preview.value.revision !== revision.value)

  watch(draft, () => {
    revision.value++
    failure.value = undefined
  }, { flush: 'sync' })

  function snapshot() {
    return { preview: preview.value, failure: failure.value, revision: revision.value }
  }

  function restore(saved?: ReturnType<typeof snapshot>) {
    preview.value = saved?.preview
    failure.value = saved?.failure
    if (saved) revision.value = saved.revision
  }

  function restoreImported(image?: ImportedImage) {
    restore()
    if (!image) return
    const { color, body, mode } = draft.value
    preview.value = { ...image, mathSize: draft.value.size, revision: revision.value, color, body, mode }
  }

  function release(...images: (CompileResult | undefined)[]) {
    const ids = images.flatMap(image => image && image.resultID < 0 ? [image.resultID] : [])
    if (ids.length) void desktop.ReleaseImports?.(ids).catch(() => {})
  }

  async function compile(retain: number[] = [], auto = false, formulaID?: string) {
    if (busy.value) return
    const request = { ...draft.value, revision: revision.value, retain, auto, formulaID }
    busy.value = true
    failure.value = undefined
    try {
      const result = await desktop.Compile(request)
      if (result.cancelled || result.revision !== request.revision) return
      if (result.image) {
        release(preview.value)
        preview.value = { ...result, color: request.color, body: request.body, mode: request.mode }
      } else if (result.revision === revision.value) failure.value = result
    } catch (e) {
      if (request.revision === revision.value) {
        failure.value = { message: String(e), log: '', section: '', line: 0, revision: request.revision }
      }
    } finally {
      busy.value = false
      cancelling.value = false
    }
  }

  async function cancel() {
    if (!busy.value || cancelling.value) return
    cancelling.value = true
    try { await desktop.CancelCompile() }
    catch (e) {
      cancelling.value = false
      failure.value = { message: String(e), log: '', section: '', line: 0, revision: revision.value }
    }
  }

  return { busy, cancelling, preview, stale, failure, compile, cancel, snapshot, restore, restoreImported, release }
}
