import type { Preamble } from './bridge'

// A menu checkmark describes the current text. It never creates a live link.
export function matchingPreamble(list: Preamble[], preferred: number, source: string) {
  const text = source.trim()
  return list[preferred]?.source.trim() === text
    ? preferred : list.findIndex(p => p.source.trim() === text)
}

export function freeName(list: Preamble[], base: string) {
  const names = new Set(list.map(p => p.name.trim()))
  let name = base
  for (let n = 2; names.has(name); n++) name = base + ' ' + n
  return name
}

export function nameProblem(list: Preamble[]) {
  const names = new Set<string>()
  for (const p of list) {
    const name = p.name.trim()
    if (!name) return '请填写导言区名称'
    if (names.has(name)) return '导言区名称重复'
    names.add(name)
  }
  return ''
}
