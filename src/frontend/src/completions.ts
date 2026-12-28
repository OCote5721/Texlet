import {
  acceptCompletion, autocompletion, snippetCompletion, startCompletion,
  type Completion, type CompletionContext, type CompletionResult,
} from '@codemirror/autocomplete'
import { Prec } from '@codemirror/state'
import { keymap } from '@codemirror/view'

function command(name: string, count = 0, detail?: string): Completion {
  const label = '\\' + name
  if (!count) return { label, detail }
  const fields = Array.from({ length: count }, (_, i) => '{#{' + (i + 1) + '}}').join('')
  return snippetCompletion(label + fields + '#{0}', { label, displayLabel: label + '{}'.repeat(count), detail })
}

const commands: Completion[] = []
function add(names: string, count = 0) {
  for (const name of names.split(' ')) commands.push(command(name, count))
}
add('frac dfrac tfrac cfrac binom dbinom tbinom overset underset stackrel textcolor colorbox newcommand renewcommand providecommand DeclareMathOperator', 2)
add('sqrt text mathrm mathbf mathit mathsf mathtt mathcal mathbb mathfrak boldsymbol operatorname mathop mathbin mathrel mathord', 1)
add('hat widehat bar overline underline vec overrightarrow overleftarrow tilde widetilde dot ddot dddot acute grave breve check overbrace underbrace boxed phantom vphantom hphantom substack', 1)
add('usepackage documentclass color label ref eqref tag hspace vspace', 1)
add('sin cos tan cot sec csc arcsin arccos arctan sinh cosh tanh coth log ln lg exp lim limsup liminf sup inf max min arg det dim gcd ker deg hom Pr mod bmod')
add('pmod pod textrm textbf textit textsf texttt mbox', 1)
add('left right middle big Big bigg Bigg bigl bigr Bigl Bigr limits nolimits displaystyle textstyle scriptstyle scriptscriptstyle quad qquad hfill nonumber notag')
for (const entry of [
  'alpha α beta β gamma γ delta δ epsilon ϵ varepsilon ε zeta ζ eta η theta θ vartheta ϑ iota ι kappa κ varkappa ϰ lambda λ mu μ nu ν xi ξ pi π varpi ϖ rho ρ varrho ϱ sigma σ varsigma ς tau τ upsilon υ phi ϕ varphi φ chi χ psi ψ omega ω',
  'Gamma Γ Delta Δ Theta Θ Lambda Λ Xi Ξ Pi Π Sigma Σ Upsilon Υ Phi Φ Psi Ψ Omega Ω',
  'sum ∑ prod ∏ coprod ∐ int ∫ iint ∬ iiint ∭ oint ∮ infty ∞ partial ∂ nabla ∇ ell ℓ hbar ℏ Re ℜ Im ℑ aleph ℵ forall ∀ exists ∃ nexists ∄ neg ¬ emptyset ∅ varnothing ∅',
  'times × div ÷ pm ± mp ∓ cdot ⋅ cdots ⋯ ldots … dots … vdots ⋮ ddots ⋱ circ ∘ ast ∗ star ⋆ bullet • otimes ⊗ oplus ⊕ odot ⊙ bigoplus ⨁ bigotimes ⨂',
  'le ≤ leq ≤ ge ≥ geq ≥ neq ≠ ne ≠ equiv ≡ approx ≈ sim ∼ simeq ≃ cong ≅ propto ∝ ll ≪ gg ≫ perp ⊥ parallel ∥ triangle △ angle ∠',
  'in ∈ notin ∉ ni ∋ subset ⊂ supset ⊃ subseteq ⊆ supseteq ⊇ cup ∪ cap ∩ bigcup ⋃ bigcap ⋂ setminus ∖ land ∧ lor ∨ wedge ∧ vee ∨',
  'to → mapsto ↦ rightarrow → leftarrow ← leftrightarrow ↔ Rightarrow ⇒ Leftarrow ⇐ Leftrightarrow ⇔ implies ⇒ iff ⇔ longrightarrow ⟶ Longrightarrow ⟹ uparrow ↑ downarrow ↓',
  'langle ⟨ rangle ⟩ lceil ⌈ rceil ⌉ lfloor ⌊ rfloor ⌋ lvert | rvert | vert | Vert ‖ lVert ‖ rVert ‖',
]) {
  const tokens = entry.split(' ')
  for (let i = 0; i < tokens.length; i += 2) commands.push(command(tokens[i], 0, tokens[i+1]))
}

const environments = 'aligned cases matrix pmatrix bmatrix Bmatrix vmatrix Vmatrix smallmatrix gathered split equation equation* align align* gather gather* multline multline*'.split(' ')
const pairs = environments.map(name => {
  const label = '\\begin{' + name + '}'
  return snippetCompletion(label + '\n\t#{1}\n\\end{' + name + '}#{0}', { label, detail: '… \\end' })
})

// Scan control sequences without treating escaped percent signs or \\ as commands.
function code(line: string) {
  for (let i = 0; i < line.length; i++) {
    if (line[i] === '\\') i++
    else if (line[i] === '%') return line.slice(0, i)
  }
  return line
}

export function localCommands(source: string) {
  const names = new Map<string, Completion>()
  for (const line of source.split('\n')) {
    const pattern = /\\(?:newcommand|renewcommand|providecommand|DeclareMathOperator)\*?\s*(?:\{\s*\\([a-zA-Z]+)\s*\}|\\([a-zA-Z]+))\s*(?:\[(\d)\]\s*(\[)?)?/g
    for (const match of code(line).replace(/\\\\/g, '  ').matchAll(pattern)) {
      const name = match[1] ?? match[2]
      const count = Math.max(0, Number(match[3] ?? 0) - (match[4] ? 1 : 0))
      names.set('\\' + name, command(name, count, '导言区'))
    }
  }
  return names
}

// Each editor reads its own preamble lazily, including unsaved template changes.
export function completionSource(preamble: () => string) {
  let previous = ''
  let local = new Map<string, Completion>()
  function complete(ctx: CompletionContext, explicit = ctx.explicit): CompletionResult | null {
    const { state, pos } = ctx
    if (!state.selection.main.empty || state.selection.ranges.length !== 1) return null
    const line = state.doc.lineAt(pos)
    const before = line.text.slice(0, pos - line.from)
    const match = /\\([A-Za-z]*|begin\{[A-Za-z*]*)$/.exec(before)
    if (!match || (!explicit && match[1].length < 2) || code(before).length !== before.length) return null
    let start = match.index
    while (start > 0 && before[start - 1] === '\\') start--
    if ((match.index - start) % 2) return null
    const after = line.text.slice(pos - line.from)
    if (/^[A-Za-z]/.test(after)) return null
    const prefix = match[0]
    const source = preamble()
    if (source !== previous) {
      previous = source
      local = localCommands(source)
    }
    let options = [...local.values(), ...commands.filter(c => !local.has(c.label)), ...pairs]
      .filter(c => c.label.startsWith(prefix) || (prefix === '\\fra' || prefix === '\\frac') && /^\\[dt]frac$/.test(c.label))
    const env = prefix.startsWith('\\begin{')
    // Leave existing arguments and optional arguments intact.
    if (!env && /^[{\[]/.test(after)) {
      options = options.filter(c => !c.label.startsWith('\\begin{')).map(({ label, detail }) => ({ label, detail }))
    }
    if (!options.length || (!explicit && options.some(c => c.label === prefix && !c.apply))) return null
    return {
      from: line.from + match.index, to: pos + (env && after.startsWith('}') ? 1 : 0),
      options, filter: false,
      update: (_result, _from, _to, next) => complete(next, explicit),
    }
  }
  return complete
}

export function commandCompletion(automatic: boolean, preamble: () => string) {
  return [
    // The standard macOS Option-I binding can enter a dead key in WKWebView.
    Prec.highest(keymap.of([
      { key: 'Mod-j', run: startCompletion },
      { key: 'Tab', run: acceptCompletion },
    ])),
    autocompletion({
      override: [completionSource(preamble)], activateOnTyping: automatic,
      activateOnTypingDelay: 110, interactionDelay: 0, icons: false,
    }),
  ]
}
