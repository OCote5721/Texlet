import { computed, ref, watch } from 'vue'
import type { SyntaxMode } from './texLanguage'
import type { ImportedImage, useCompilation } from './useCompilation'
import type { CompileRequest, Settings } from './bridge'

export const modes = ['Align', 'Display', 'Inline', 'Text'] as const

// Imported formulas may have finer precision than the editor's half-point step.
export function formatPointSize(size: number) {
  return Number.isInteger(size) ? size.toFixed(1) : String(size)
}

// Match LaTeXiT 2.16.6 MyDocument.detectLatexMode on raw body text.
// Keep detection synchronous with editing, including a paste immediately followed by compile.
export function detectMode(body: string) {
  const dollar = body.indexOf('$')
  if (dollar >= 0 && body.lastIndexOf('$') > dollar + 1) return 'Text'
  const bracket = body.indexOf('\\[')
  if (bracket >= 0 && body.indexOf('\\]', bracket + 2) >= 0) return 'Text'

  // Avoid a greedy regex with backreferences while an environment is half typed.
  const opened = new Set<string>()
  for (const [, token, name] of body.matchAll(/\\(begin|end)\{([^{}]+)\}/g)) {
    if (token === 'begin') opened.add(name)
    else if (opened.has(name)) return 'Text'
  }
  return body.includes('&') || body.includes('\\\\') ? 'Align' : 'Display'
}

type Initial = Pick<Settings, 'preambles' | 'defaultPreambleIndex' | 'defaultMode' | 'defaultSize' | 'defaultColor'>

export function useFormula(initial: Initial, sample: boolean, seed?: CompileRequest | null) {
  // Copy defaults once. Settings broadcasts must never change an open document.
  // An empty ID refers to the unique ID allocated by Go for this editor.
  const formulaID = ref(seed?.formulaID)
  const body = ref(seed?.body ?? (sample ? 'E=mc^2' : ''))
  const preamble = ref(seed?.preamble ?? initial.preambles![initial.defaultPreambleIndex].source)
  const requested = ref(seed?.mode ?? initial.defaultMode)
  const size = ref(seed?.size ?? initial.defaultSize)
  const color = ref(seed?.color ?? initial.defaultColor)
  const mode = computed(() => requested.value === 'Auto' ? detectMode(body.value) : requested.value)
  // Display and Align share a block scope so Auto can switch without recoloring the editor.
  const syntax = computed<SyntaxMode>(() => mode.value === 'Text' ? 'text' : mode.value === 'Inline' ? 'inline' : 'block')
  const draft = computed(() => ({
    body: body.value, preamble: preamble.value, mode: mode.value, size: size.value, color: color.value,
  }))
  return { formulaID, body, preamble, requested, mode, syntax, size, color, draft }
}

// Text edits live in CodeMirror. Each import is a boundary between complete
// documents, including both independent editor histories and the preview.
export function useImports<T>(
  formula: ReturnType<typeof useFormula>, compilation: ReturnType<typeof useCompilation>,
  capture: () => T, restore: (state?: T) => void,
) {
  const imported = ref(false)
  const { body, preamble, requested, color, size } = formula
  function snapshot() {
    return {
      draft: { ...formula.draft.value, formulaID: formula.formulaID.value, mode: requested.value },
      imported: imported.value, output: compilation.snapshot(), ui: capture(),
    }
  }
  type Snapshot = ReturnType<typeof snapshot>
  const past: Snapshot[] = []
  const future: Snapshot[] = []
  function clearFuture() {
    compilation.release(...future.map(item => item.output.preview))
    future.length = 0
  }
  let replacing = false
  watch([body, preamble, requested, color, size], () => {
    if (!replacing) clearFuture()
  }, { flush: 'sync' })

  function apply(data: Omit<CompileRequest, 'revision' | 'retain'>, saved?: Snapshot, image?: ImportedImage) {
    replacing = true
    try {
      formula.formulaID.value = data.formulaID
      body.value = data.body
      preamble.value = data.preamble
      requested.value = data.mode
      color.value = data.color
      size.value = data.size
      imported.value = saved?.imported ?? true
      if (saved) compilation.restore(saved.output)
      else compilation.restoreImported(image)
      restore(saved?.ui)
    } finally { replacing = false }
  }

  function recover(data: Omit<CompileRequest, 'revision' | 'retain'> & { preview?: ImportedImage }) {
    if (compilation.busy.value) {
      compilation.release(data.preview)
      return false
    }
    clearFuture()
    past.push(snapshot())
    if (past.length > 4) compilation.release(past.shift()?.output.preview)
    apply(data, undefined, data.preview)
    return true
  }
  function step(redo: boolean) {
    if (compilation.busy.value) return false
    const target = (redo ? future : past).pop()
    if (!target) return false
    const dest = redo ? past : future
    dest.push(snapshot())
    apply(target.draft, target)
    return true
  }
  function compile() {
    const ids = [...past, ...future].flatMap(s => s.output.preview && s.output.preview.resultID > 0 ? [s.output.preview.resultID] : [])
    return compilation.compile(ids, requested.value === 'Auto', formula.formulaID.value)
  }
  return { imported, recover, step, compile, available: (redo: boolean) => !!(redo ? future : past).length }
}
