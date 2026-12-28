// Only import KaTeX for a MathML transfer. Preview and printing still use XeLaTeX.
export async function mathMarkup(body: string, mode: string) {
  if (body.length > 32768) throw new Error('公式过长，无法转换为 MathML')
  const { renderToString } = await import('katex')
  let input = body.trim()
  let displayMode = mode !== 'Inline'
  if (mode === 'Align') input = '\\begin{aligned}\n' + input + '\n\\end{aligned}'
  if (mode === 'Text') {
    const pair = [['$$','$$'],['\\[','\\]'],['\\(','\\)'],['$','$']].find(([l,r]) => input.startsWith(l) && input.endsWith(r))
    if (pair) {
      displayMode = pair[0] === '$$' || pair[0] === '\\['
      input = input.slice(pair[0].length, -pair[1].length)
    } else if (!input.startsWith('\\begin{')) input = '\\text{' + input + '}'
  }
  try {
    const html = renderToString(input + '\n', {
      displayMode, output: 'mathml', strict: 'error', throwOnError: true, maxExpand: 500, maxSize: 100,
      trust: () => { throw new Error('unsupported command') },
    })
    // Keep only the presentation tree. The opt-in LaTeXiT comment owns source storage.
    const math = html.match(/<math\b[^>]*>[\s\S]*?<\/math>/)?.[0]
    if (math && !math.includes('<merror')) return math.replace(/<annotation\b[^>]*>[\s\S]*?<\/annotation>/g, '')
  } catch { /* unsupported macro or environment */ }
  throw new Error('无法转换为 MathML，请检查自定义命令或改用 SVG')
}
