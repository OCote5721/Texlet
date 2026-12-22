import { computed, ref } from 'vue'
import type { Settings } from './bridge'

export const modes = ['Align', 'Display', 'Inline', 'Text'] as const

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

type Initial = Pick<Settings, 'defaultPreamble' | 'defaultMode' | 'defaultSize' | 'defaultColor'>

export function useFormula(initial: Initial, sample: boolean) {
  // Copy defaults once. Settings broadcasts must never change an open document.
  const body = ref(sample ? 'E=mc^2' : '')
  const preamble = ref(initial.defaultPreamble)
  const requested = ref(initial.defaultMode)
  const size = ref(initial.defaultSize)
  const color = ref(initial.defaultColor)
  const mode = computed(() => requested.value === 'Auto' ? detectMode(body.value) : requested.value)
  const draft = computed(() => ({
    body: body.value, preamble: preamble.value, mode: mode.value, size: size.value, color: color.value,
  }))
  return { body, preamble, requested, mode, size, color, draft }
}
