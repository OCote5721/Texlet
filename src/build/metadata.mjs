import { readFileSync, writeFileSync } from 'node:fs'
import { project } from './project.mjs'

const [target, source, output] = process.argv.slice(2)
const { name, identifier, executable, version, build } = project

if (target === 'name') {
  console.log(executable)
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
