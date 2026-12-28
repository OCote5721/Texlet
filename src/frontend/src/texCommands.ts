// Shared by the highlighter and completion list. No TeX installation is required.
export const operators = 'sin cos tan cot sec csc arcsin arccos arctan sinh cosh tanh coth log ln lg exp lim limsup liminf sup inf max min arg det dim gcd ker deg hom'.split(' ')

export const symbols = new Map<string, string>()
for (const entry of [
  'alpha α beta β gamma γ delta δ epsilon ϵ varepsilon ε zeta ζ eta η theta θ vartheta ϑ iota ι kappa κ varkappa ϰ lambda λ mu μ nu ν xi ξ pi π varpi ϖ rho ρ varrho ϱ sigma σ varsigma ς tau τ upsilon υ phi ϕ varphi φ chi χ psi ψ omega ω',
  'Gamma Γ Delta Δ Theta Θ Lambda Λ Xi Ξ Pi Π Sigma Σ Upsilon Υ Phi Φ Psi Ψ Omega Ω',
  'sum ∑ prod ∏ coprod ∐ int ∫ iint ∬ iiint ∭ oint ∮ infty ∞ partial ∂ nabla ∇ ell ℓ hbar ℏ Re ℜ Im ℑ aleph ℵ forall ∀ exists ∃ nexists ∄ neg ¬ emptyset ∅ varnothing ∅',
  'times × div ÷ pm ± mp ∓ cdot ⋅ cdots ⋯ ldots … dots … vdots ⋮ ddots ⋱ circ ∘ ast ∗ star ⋆ bullet • otimes ⊗ oplus ⊕ odot ⊙ bigoplus ⨁ bigotimes ⨂',
  'le ≤ leq ≤ ge ≥ geq ≥ neq ≠ ne ≠ equiv ≡ approx ≈ sim ∼ simeq ≃ cong ≅ propto ∝ ll ≪ gg ≫ perp ⊥ parallel ∥ triangle △ angle ∠',
  'in ∈ notin ∉ ni ∋ subset ⊂ supset ⊃ subseteq ⊆ supseteq ⊇ cup ∪ cap ∩ bigcup ⋃ bigcap ⋂ setminus ∖ land ∧ lor ∨ wedge ∧ vee ∨',
  'to → mapsto ↦ rightarrow → leftarrow ← leftrightarrow ↔ Rightarrow ⇒ Leftarrow ⇐ Leftrightarrow ⇔ implies ⇒ iff ⇔ longrightarrow ⟶ Longrightarrow ⟹ uparrow ↑ downarrow ↓',
  'therefore ∴ because ∵ asymp ≍ prec ≺ succ ≻ preceq ⪯ succeq ⪰ nsubseteq ⊈ nsupseteq ⊉ triangleq ≜',
  'ominus ⊖ oslash ⊘ bigodot ⨀ bigvee ⋁ bigwedge ⋀ sqcup ⊔ sqcap ⊓ complement ∁ top ⊤ bot ⊥',
  'hookrightarrow ↪ hookleftarrow ↩ longleftarrow ⟵ longleftrightarrow ⟷ Longleftarrow ⟸ Longleftrightarrow ⟺ rightarrowtail ↣ leftrightarrows ⇆',
  'langle ⟨ rangle ⟩ lceil ⌈ rceil ⌉ lfloor ⌊ rfloor ⌋ lvert | rvert | vert | Vert ‖ lVert ‖ rVert ‖',
]) {
  const tokens = entry.split(' ')
  for (let i = 0; i < tokens.length; i += 2) symbols.set(tokens[i], tokens[i+1])
}

export const environments = 'aligned cases matrix pmatrix bmatrix Bmatrix vmatrix Vmatrix smallmatrix gathered split equation equation* align align* gather gather* multline multline*'.split(' ')
