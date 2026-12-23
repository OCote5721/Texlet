// Only prune bundles whose complete file contents are in a recorded Mac ZIP.
// Never extract an archive into the project, or delete the live release.
import { execFileSync, spawnSync } from 'node:child_process'
import { existsSync, lstatSync, mkdirSync, readdirSync, readFileSync, renameSync, rmSync } from 'node:fs'
import { join } from 'node:path'
import { digest } from './stamp.mjs'

export function compactArchives(root, executable) {
  const retired = join(root, 'tmp', 'retired')
  if (existsSync(retired) && !lstatSync(retired).isDirectory()) {
    console.warn('跳过归档整理，临时目录异常')
    return
  }
  const app = executable + '.app'
  for (const build of readdirSync(join(root, 'archive'), { withFileTypes: true })) {
    if (!build.isDirectory() || !/^[\d.]+-build\d+$/.test(build.name)) continue
    const dir = join(root, 'archive', build.name)
    const saved = join(retired, build.name + '.app')
    const bundle = existsSync(join(dir, app)) ? join(dir, app) : saved
    if (!existsSync(bundle)) continue
    try {
      const info = readFileSync(join(dir, 'BUILD_INFO.md'), 'utf8')
      const zip = readdirSync(dir).find(name => name.startsWith(executable + '-') && /-macos-(arm64|amd64)\.zip$/.test(name))
      if (!zip) throw Error('缺少 macOS ZIP')
      const path = join(dir, zip)
      if (!lstatSync(path).isFile() || !info.includes('](' + zip + ') · SHA-256 `' + digest(readFileSync(path)) + '`')) {
        throw Error('ZIP 摘要与记录不符')
      }
      execFileSync('unzip', ['-tq', path])
      if (!lstatSync(bundle).isDirectory()) throw Error('应用目录异常')
      for (const file of readdirSync(bundle, { recursive: true })) {
        const local = join(bundle, file)
        const st = lstatSync(local)
        if (st.isDirectory()) continue
        if (!st.isFile() || /[*?\\[\]]/.test(file)) throw Error('存在非常规文件')
        const copy = execFileSync('unzip', ['-p', path, app + '/' + file], { maxBuffer: st.size + 65536 })
        if (!copy.equals(readFileSync(local))) throw Error(file + ' 内容不同')
      }
      const binary = join(bundle, 'Contents', 'MacOS', executable)
      if (!existsSync(binary)) throw Error('缺少主程序')
      const inUse = spawnSync('/usr/sbin/lsof', ['-t', binary])
      if (inUse.status === 1 && !inUse.stderr.length) {
        rmSync(bundle, { recursive: true })
        console.log(build.name, '已核对并移除重复应用')
      } else if (inUse.status === 0 && bundle !== saved && !existsSync(saved)) {
        mkdirSync(retired, { recursive: true })
        renameSync(bundle, saved)
        console.log(build.name, '应用仍在使用，下次交付时重新检查')
      } else if (inUse.status !== 0) throw Error('无法判断应用是否正在运行')
    } catch (e) {
      console.warn(build.name, '保留应用', e.message)
    }
  }
}
