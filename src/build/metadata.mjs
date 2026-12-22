import { readFileSync, writeFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'

const [target, source, output] = process.argv.slice(2)
const { name, identifier, executable, version, build, channel, tray } =
  JSON.parse(readFileSync(new URL('../app.json', import.meta.url), 'utf8'))
if (!/^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,54}$/u.test(name) ||
    !/^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$/.test(identifier) ||
    !/^[A-Za-z][A-Za-z0-9_-]{0,49}$/.test(executable) ||
    /^(CON|PRN|AUX|NUL|COM\d|LPT\d)$/i.test(executable) ||
    !/^\d+\.\d+\.\d+$/.test(version) || version.split('.').some(x => +x > 65535) ||
    !Number.isInteger(build) || build < 1 || build > 65535 ||
    !['DEV', 'BETA', 'RELEASE'].includes(channel) || typeof tray !== 'boolean') {
  throw new Error('Invalid app.json. See docs/INITIALIZE.md')
}
if (target === 'name') {
  console.log(executable)
} else if (target === 'stamp') {
  if (channel !== 'DEV') process.exit(0)
  const flags = ['-X', 'main.builtAt=' + new Date().toISOString()]
  try {
    const git = (...args) => execFileSync('git', args, {
      cwd: new URL('../', import.meta.url), encoding:'utf8', stdio:['ignore','pipe','ignore']
    }).trim()
    git('ls-files', '--error-unmatch', 'app.json')
    const revision = git('rev-parse', '--short', 'HEAD')
    const dirty = git('status', '--porcelain', '--', '.') !== ''
    flags.push('-X', 'main.revision=' + revision + (dirty ? '-dirty' : ''))
  } catch {
    // Source archives and machines without Git still get a build timestamp.
  }
  console.log(flags.join(' '))
} else if (target === 'darwin') {
  let plist = readFileSync(source, 'utf8')
  const fields = { CFBundleName:name, CFBundleExecutable:executable, CFBundleIdentifier:identifier,
    CFBundleShortVersionString:version, CFBundleVersion:build }
  for (const [key,value] of Object.entries(fields)) {
    const pattern = new RegExp('(<key>'+key+'</key>\\s*<string>)[^<]*(</string>)')
    if (!pattern.test(plist)) throw new Error('Missing '+key)
    plist = plist.replace(pattern, (_,start,end)=> start + value + end)
  }
  writeFileSync(output, plist)
} else if (target === 'windows') {
  const info = JSON.parse(readFileSync(source, 'utf8'))
  const fileVersion = version+'.'+build
  info.fixed = {file_version:fileVersion, product_version:version}
  info.info['0409'] = {FileVersion:fileVersion, ProductVersion:version, FileDescription:name, ProductName:name}
  writeFileSync(output, JSON.stringify(info, null, 2))
  const manifest = readFileSync(new URL('./windows/wails.exe.manifest',import.meta.url),'utf8')
  writeFileSync(output+'.manifest',manifest.replace('__APP_ID__',identifier).replace('0.1.0.0',fileVersion))
} else throw new Error('Invalid target')
