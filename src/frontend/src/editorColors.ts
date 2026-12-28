import type { Settings } from './bridge'

export const palettes = [
  { value: 'texlet', label: 'TeXlet' }, { value: 'one', label: 'One Dark Pro' },
  { value: 'github', label: 'GitHub' }, { value: 'dracula', label: 'Dracula' },
  { value: 'tokyo', label: 'Tokyo Night' }, { value: 'catppuccin', label: 'Catppuccin' },
]

// UI colors are independent. All palettes share the same lexical roles.
// The dark One Dark Pro mapping was calibrated with math and preamble fixtures.
type Palette = {
  command: string; number: string; comment: string; bracket: string; variable: string
  fn: string; symbol: string; macro: string; parameter: string
  block?: string; plain?: string; package?: string
}
const light: Record<string, Palette> = {
  texlet: {
    command: '#2357b8', number: '#984c1f', comment: '#487350', bracket: '#575553', variable: 'var(--text)',
    fn: '#2357b8', symbol: '#14705f', macro: '#15667d', parameter: '#8c4178', package: '#855317',
  },
  one: {
    command: '#8541ad', number: '#a14c09', comment: '#626d7a', bracket: '#815812', variable: '#815812',
    fn: '#246398', symbol: '#437426', macro: '#107182', parameter: '#ae3645', block: '#246398',
  },
  github: {
    command: '#6639ba', number: '#0550ae', comment: '#57606a', bracket: '#953800', variable: '#116329',
    fn: '#6639ba', symbol: '#0550ae', macro: '#a40e26', parameter: '#953800',
  },
  dracula: {
    command: '#ad1670', number: '#7340b8', comment: '#586885', bracket: '#00758a', variable: '#13744e',
    fn: '#ad1670', symbol: '#00758a', macro: '#7340b8', parameter: '#975120',
  },
  tokyo: {
    command: '#2854be', number: '#994e0a', comment: '#5d6785', bracket: '#7948ae', variable: '#126775',
    fn: '#2854be', symbol: '#5f7211', macro: '#7948ae', parameter: '#a63458',
  },
  catppuccin: {
    command: '#8839cf', number: '#ae4105', comment: '#626880', bracket: '#145caa', variable: '#a33154',
    fn: '#145caa', symbol: '#387125', macro: '#126775', parameter: '#a33154',
  },
}
const dark: Record<string, Palette> = {
  texlet: {
    command: '#88baff', number: '#edb88b', comment: '#8dbc96', bracket: '#a9a6a2', variable: 'var(--text)',
    fn: '#88baff', symbol: '#83d6b8', macro: '#7ecbdc', parameter: '#e89dce', package: '#e6c688',
  },
  one: {
    command: '#c678dd', number: '#d19a66', comment: '#7f848e', bracket: '#e5c07b', variable: '#e5c07b',
    fn: '#61afef', symbol: '#98c379', macro: '#56b6c2', parameter: '#e06c75', block: '#61afef', plain: '#abb2bf',
  },
  github: {
    command: '#d2a8ff', number: '#79c0ff', comment: '#8b949e', bracket: '#ffa657', variable: '#7ee787',
    fn: '#d2a8ff', symbol: '#79c0ff', macro: '#ff7b72', parameter: '#ffa657',
  },
  dracula: {
    command: '#ff79c6', number: '#bd93f9', comment: '#92a0cc', bracket: '#8be9fd', variable: '#50fa7b',
    fn: '#ff79c6', symbol: '#8be9fd', macro: '#bd93f9', parameter: '#ffb86c',
  },
  tokyo: {
    command: '#7aa2f7', number: '#ff9e64', comment: '#919bc7', bracket: '#bb9af7', variable: '#7dcfff',
    fn: '#7aa2f7', symbol: '#9ece6a', macro: '#bb9af7', parameter: '#f7768e',
  },
  catppuccin: {
    command: '#cba6f7', number: '#fab387', comment: '#9399b2', bracket: '#89b4fa', variable: '#f38ba8',
    fn: '#89b4fa', symbol: '#a6e3a1', macro: '#94e2d5', parameter: '#f5c2e7',
  },
}
type Options = Pick<Settings, 'editorAppearance' | 'theme' | 'highlightLight' | 'highlightDark'>
export function editorColors(prefs: Options, systemDark: boolean) {
  const mode = prefs.editorAppearance === 'auto' ? prefs.theme : prefs.editorAppearance
  const isDark = mode === 'system' ? systemDark : mode === 'dark'
  const colors = isDark ? dark : light
  const key = isDark ? prefs.highlightDark : prefs.highlightLight
  const palette = colors[key] ?? colors.texlet
  const chrome = prefs.editorAppearance === 'auto' ? {} : isDark ? {
    '--input': '#181817', '--panel': '#292826', '--divider': '#32312f', '--border': '#393836',
    '--text': '#f1f0ee', '--muted': '#aaa7a4', '--accent': '#479cff', '--accent-fg': '#091622',
  } : {
    '--input': '#fff', '--panel': '#ecebea', '--divider': '#dedcda', '--border': '#d4d2cf',
    '--text': '#242321', '--muted': '#575553', '--accent': '#0066da', '--accent-fg': '#fff',
  }
  return {
    ...chrome, colorScheme: isDark ? 'dark' : 'light',
    '--tex-command': palette.command, '--tex-number': palette.number, '--tex-comment': palette.comment,
    '--tex-bracket': palette.bracket, '--tex-variable': palette.variable, '--tex-block': palette.block ?? palette.variable,
    '--tex-slash': palette.number, '--tex-operator': palette.number, '--tex-function': palette.fn,
    '--tex-macro': palette.macro, '--tex-parameter': palette.parameter, '--tex-symbol': palette.symbol,
    '--tex-plain': palette.plain ?? 'var(--text)', '--tex-package': palette.package ?? palette.variable,
  }
}
