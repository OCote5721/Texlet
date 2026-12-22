import { readFileSync } from 'node:fs'

export const config = 'app.json'
export const project = JSON.parse(readFileSync(new URL('../' + config, import.meta.url)))
const { name, identifier, executable, version, build, channel, tray } = project
if (!/^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,54}$/u.test(name) ||
    !/^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$/.test(identifier) ||
    !/^[A-Za-z][A-Za-z0-9_-]{0,49}$/.test(executable) ||
    /^(CON|PRN|AUX|NUL|COM\d|LPT\d)$/i.test(executable) ||
    !/^\d+\.\d+\.\d+$/.test(version) || version.split('.').some(x => +x > 65535) ||
    !Number.isInteger(build) || build < 1 || build > 65535 ||
    !['DEV', 'BETA', 'RELEASE'].includes(channel) || typeof tray !== 'boolean') {
  throw new Error('Invalid app.json. See docs/INITIALIZE.md')
}
