import type { Settings } from './bridge'

export const palettes = [
  { value: 'texlet', label: 'TeXlet' }, { value: 'one', label: 'One Dark Pro' },
  { value: 'github', label: 'GitHub' }, { value: 'dracula', label: 'Dracula' },
  { value: 'tokyo', label: 'Tokyo Night' }, { value: 'catppuccin', label: 'Catppuccin' },
]

// TeXlet adaptations for light and dark backgrounds, independent of the chrome.
// Each row contains command, number, comment, delimiter and variable colors.
const light: Record<string, string[]> = {
  texlet: ['#2357b8', '#984c1f', '#487350', '#575553', 'var(--text)'],
  one: ['#8541ad', '#a14c09', '#626d7a', '#246398', '#ae3645'],
  github: ['#6639ba', '#0550ae', '#57606a', '#953800', '#116329'],
  dracula: ['#ad1670', '#7340b8', '#586885', '#00758a', '#13744e'],
  tokyo: ['#2854be', '#994e0a', '#5d6785', '#7948ae', '#126775'],
  catppuccin: ['#8839cf', '#ae4105', '#626880', '#145caa', '#a33154'],
}
const dark: Record<string, string[]> = {
  texlet: ['#88baff', '#edb88b', '#8dbc96', '#a9a6a2', 'var(--text)'],
  one: ['#c678dd', '#d19a66', '#9098a6', '#61afef', '#e06c75'],
  github: ['#d2a8ff', '#79c0ff', '#8b949e', '#ffa657', '#7ee787'],
  dracula: ['#ff79c6', '#bd93f9', '#92a0cc', '#8be9fd', '#50fa7b'],
  tokyo: ['#7aa2f7', '#ff9e64', '#919bc7', '#bb9af7', '#7dcfff'],
  catppuccin: ['#cba6f7', '#fab387', '#9399b2', '#89b4fa', '#f38ba8'],
}
type Options = Pick<Settings, 'editorAppearance' | 'theme' | 'highlightLight' | 'highlightDark'>
export function editorColors(prefs: Options, systemDark: boolean) {
  const mode = prefs.editorAppearance === 'auto' ? prefs.theme : prefs.editorAppearance
  const isDark = mode === 'system' ? systemDark : mode === 'dark'
  const colors = isDark ? dark : light
  const key = isDark ? prefs.highlightDark : prefs.highlightLight
  const [command, number, comment, bracket, variable] = colors[key] ?? colors.texlet
  const chrome = prefs.editorAppearance === 'auto' ? {} : isDark ? {
    '--input': '#181817', '--panel': '#292826', '--divider': '#32312f', '--border': '#393836',
    '--text': '#f1f0ee', '--muted': '#aaa7a4', '--accent': '#479cff', '--accent-fg': '#091622',
  } : {
    '--input': '#fff', '--panel': '#ecebea', '--divider': '#dedcda', '--border': '#d4d2cf',
    '--text': '#242321', '--muted': '#575553', '--accent': '#0066da', '--accent-fg': '#fff',
  }
  return {
    ...chrome, colorScheme: isDark ? 'dark' : 'light',
    '--tex-command': command, '--tex-number': number, '--tex-comment': comment,
    '--tex-bracket': bracket, '--tex-variable': variable,
  }
}
