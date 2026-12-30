# Windows 专项开发与验收

以 0.1.0 DEV Build 31 为起点。Windows x64 是首版发布目标，macOS ARM64 提供交互和编译回归参照。Windows ARM64 仅按需在 Parallels Desktop 检查布局和基础交互。Linux 暂缓。

## Build 31 基线

Windows x64 已通过 Go 交叉编译。本轮没有 Windows 运行记录。下表依据源码列出可复用部分，验收通过后再更新运行状态。

| 范围 | 已有入口 | 仍需验证或补齐 |
| --- | --- | --- |
| 桌面窗口 | [WindowsCaption.vue](../src/frontend/src/components/WindowsCaption.vue)、[frame_windows.go](../src/frame_windows.go)、[toolbar_windows.go](../src/toolbar_windows.go) | 标题栏、置顶、焦点、缩放、关闭与重启 |
| 编译与预览 | [XeLaTeX](../src/internal/tex/xelatex.go)、[Ghostscript](../src/internal/tex/ghostscript.go)、[PDF 原件预览](../src/original_pdf_other.go) | 验证工具探测和手选路径。PDF 原件预览依赖 PATH 中的 pdftocairo |
| 菜单 | [预览菜单](../src/frontend/src/previewMenu.ts)和窗口内 Vue 浮层 | 独立弹窗、子菜单、键盘与跨屏定位 |
| 公式传输 | [文件打开与单文件拖入](../src/import_other.go)、[文件回退](../src/transfer_other.go) | 实测文件通路，补图片粘贴、复制和拖出 |
| 进程管理 | [外部工具入口](../src/internal/tex/worker.go)、[非 macOS 隔离入口](../src/internal/tex/worker_other.go)、[取消逻辑](../src/internal/tex/cancel_other.go) | Windows 当前只取消直接子进程，尚无系统级隔离。限可信输入 |

## 分轮验收

编号随实际工作量调整。每轮分别记录交叉编译、目标机运行和未测项。以下复选框只在对应环境取得结果后勾选。

### Build 32 · 启动与基本工作流

- [ ] 按 [README 构建步骤](../README.md#从-mac-交叉编译-windows) 生成 x64 EXE。记录 Windows 版本、进程架构、WebView2 版本和显示缩放。ARM64 试用包分目录保存。
- [ ] 测试首次启动、重复启动、新窗口、独立副本、关闭单窗、关闭最后一个编辑窗口和重启。确认编号、草稿隔离、偏好和窗口尺寸符合预期。
- [ ] 检查标题栏拖动、双击、最小化、最大化与还原。置顶后新建窗口，分别打开设置及历史，核对焦点、层级和关闭行为。
- [ ] 工具缺失时仍能编辑。验证自动探测、手选含空格或中文的路径、错误提示及修正后重试。记录 TeX 发行版、XeLaTeX 和 Ghostscript 版本。
- [ ] 手动编译 `E=mc^2`，检查裁切与缩放。追加 `^` 后确认报错位置，撤销并重编译。保存轮廓 PDF、重新打开、核对源码，确认导入未自动编译。

### Build 33 · WinUI 3 风格与菜单

- [ ] 按[界面约定](UI_STYLE.md#windows-弹出菜单开发要求)检查工作台、设置和历史，覆盖浅色、深色、高对比度和实色回退。
- [ ] 菜单超出主窗口仍完整可用。验证屏幕边缘、混合 DPI、置顶、方向键、Esc、失焦关闭及返回编辑器后的选区。

### Build 34 · 图片与文件传输

- [ ] 分开验证文件打开、资源管理器拖入、图片粘贴、复制、拖出和另存。先验轮廓 PDF、普通 PDF 和 PNG，再逐格式记录载体与降级行为。
- [ ] 核对工作台、历史和收藏快照。编辑后未重编译时，旧图只携带旧源码。分别检查嵌入开关、文本复制和导入撤销。

### Build 35 · 编译隔离

- [ ] 评估 AppContainer 和 Job Object。分别验证文件与网络访问边界、资源限制、进程树取消及退出清理。隔离失败不得静默降级。
- [ ] 使用临时测试文件及回环监听器做对照。回归中文、字体、矩阵、并发、超时和转换工具。导入图片不得指定执行路径或启动参数。

### Build 36 · Office 与交付

- [ ] 按[兼容性记录](COMPATIBILITY.md#windows-与-office-验收记录)验证本机及跨平台 PPTX 保存、关闭、重开和公式取回。
- [ ] 在干净的 Windows x64 环境检查安装、首次启动、依赖缺失、更新和卸载。记录包版本、架构、校验值及已知限制。

## 记录方式

每次验收记录 Build、提交、系统及架构、依赖版本、复现步骤、预期与实际结果。注明原生 x64、虚拟机或模拟运行环境。ARM64 界面结果不计入 x64 运行验收。共享核心变更同时回归 macOS。发布阶段及其余工作见[路线图](ROADMAP.md#首版收尾)。
