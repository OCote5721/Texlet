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
