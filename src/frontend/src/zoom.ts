// Equal travel to half and double size. Keep 100% exactly at the centre.
export function zoomPercent(position: number) {
  return Math.round(100 * 2 ** (4 * Math.max(0, Math.min(1, position)) - 2))
}

export function zoomPosition(percent: number) {
  return (Math.log2(percent / 100) + 2) / 4
}

export function zoomStep(percent: number, step: number) {
  return step === 0 ? 100 : Math.min(400, Math.max(25, percent + step * 25))
}

// Follow the canvas down to very small percentages for unusually long equations.
// The manual control keeps its original 25–400% range.
export function fitPercent(width: number, height: number, availableWidth: number, availableHeight: number) {
  if (Math.min(width, height, availableWidth, availableHeight) <= 0) return 100
  const fit = 100 * Math.min(1, availableWidth / width, availableHeight / height)
  return fit < 1 ? fit : Math.floor(fit)
}

function luminance(hex: string) {
  const [r, g, b] = [1, 3, 5].map(start => {
    const c = parseInt(hex.slice(start, start + 2), 16) / 255
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

export function previewPaper(base: string, ink?: string) {
  const bg = luminance(base)
  if (ink) {
    const fg = luminance(ink)
    const contrast = (Math.max(bg, fg) + 0.05) / (Math.min(bg, fg) + 0.05)
    if (contrast < 3) {
      const dark = fg > 0.179
      return { color: dark ? '#141414' : '#ffffff', dark }
    }
  }
  return { color: base, dark: bg < 0.179 }
}
