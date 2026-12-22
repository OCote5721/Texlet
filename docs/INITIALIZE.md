# 模板初始化说明（归档）

> 以下说明来自 WailsDesktopStarter 0.1.0，描述原始模板。TeXlet 已完成初始化。日常开发请从[项目首页](../README.md)开始，不要重复执行本页的替换步骤。

把 ZIP 解压到一个新的空目录。可以先原样试跑。只有准备作为新项目开发时才执行本页。不要在模板 ZIP 或原始工程里批量替换。

## 交给开发助手

> 请阅读 AGENTS.md 和 INITIALIZE.md，初始化为【应用名】。标识符【反向域名】，可执行名【英文名】，Go 模块【模块路径】，托盘【开或关】。先保留组件展示页。请在本目录内修改，构建并检查配置隔离、窗口标题、关于页及包元数据。不要自动推送、发布或覆盖已有应用。

## 1. 设置应用身份

只改 `src/app.json` 即可改变打包和运行身份。例子如下。

```json
{
  "name": "Paper Desk",
  "identifier": "org.example.paperdesk",
  "executable": "PaperDesk",
  "version": "0.1.0",
  "build": 1,
  "channel": "DEV",
  "tray": false
}
```

- `name` 是窗口和关于页显示名。使用文字、数字、空格、点、下划线或连字符，以文字或数字开头。
- `identifier` 使用项目自己的唯一反向域名。用小写字母开头，段内可用数字和连字符。该值决定单实例、macOS Bundle ID、Windows manifest 和用户配置目录。原型与正式版需要并存时请用两个不同的标识符。发布后避免随意变更。
- `executable` 是包和可执行文件的基础名称，用英文字母开头，仅含 ASCII 字母、数字、下划线、连字符。不要添加扩展名。
- `version` 是三段数字，`build` 为 1 至 65535 的整数，`channel` 可选 DEV、BETA、RELEASE。Windows 文件版本为四段数字。
- `tray` 是产品能力开关。关闭后不装载托盘，隐藏相关选项，关闭主窗口将退出。启用时用户仍可在常规设置中选择关闭行为。

## 2. 更新 Go 模块（推荐）

在 src 中执行 `go mod edit -module example.org/paperdesk`。把 `frontend/src/bridge.ts` 中两处 `starter.local/app` 同步换为 `example.org/paperdesk`。不要手动编辑 bindings。若已增加内部 Go 包，记得同步更新导入路径。

```sh
go mod tidy
wails3 generate bindings -clean=true -ts -i
wails3 package
go test ./...
go vet ./...
```

## 3. 替换视觉与业务

- 占位图标可直接使用。更新时同时替换 `src/frontend/public/mark.svg`、`src/build/darwin/AppIcon.icns` 和 `src/build/windows/AppIcon.ico`。macOS 菜单栏另用 tray_darwin.m 的系统符号。
- 从 HomeView.vue 开始替换业务。想保留三页结构时，直接把 GalleryView.vue 换成业务页最省事。
- 改导航时一起检查 App.vue 的 tabs、快捷键、toolbar_darwin.go 的索引、toolbar_darwin.m 的标签及宽度、tray.go、tray_darwin.m、tray_windows.go 和 TrayMenu.vue。减少页面数量时同步调整原生索引上限和更多菜单的命令编号。
- 加字段时修改 settings.go 的 Settings、defaults、验证和测试，然后在 SettingsView.vue 中使用生成类型。参考 [组件速查](COMPONENTS.md)。
- 更新 README、运行说明和项目规则，保留许可与来源。初始化完成后可将本文移至 docs 并修正链接。

## 4. 核对结果

- [ ] 从新目录重新生成绑定和前端资源，产物名称与 app.json 一致。
- [ ] macOS 核对 Info.plist 里的 CFBundleIdentifier、CFBundleName、CFBundleExecutable 和版本，执行 `codesign --verify --strict ../tmp/bin/PaperDesk.app`。
- [ ] Windows 查看生成的资源 JSON、manifest 及 EXE 属性，在目标机器验证窗口、下拉菜单和托盘。跨编译通过不能代替本机体验。
- [ ] 保存外观后重启，确认新目录下的设置没有改动其他应用的数据。
- [ ] 不提交 tmp、前端依赖、生成绑定、系统资源中间文件或个人配置。按需新建 Git 仓库，模板不携带历史。
