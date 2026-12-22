# TeXlet

TeXlet 是面向科研写作和演示文稿的独立桌面公式编辑器项目。先在 macOS ARM64 上验证从 PowerPoint 取回 LaTeXiT 公式、修改源码并放回幻灯片的完整流程，再完善 Windows x64 版本。

**0.1.0 DEV · Build 3 · 多窗口编辑。** 每个公式窗口都有独立的 CodeMirror 6 正文和导言区。首窗保留可缩放的静态示例，新建窗口为空白。编辑不会刷新预览，关闭公式窗口即丢弃该窗口的草稿。编译、图片回读和导出尚未接入，运行时无需安装 TeX。

## 从源码构建

准备 Go 1.26 或更高版本、Node.js 22.12+、npm 和 Git。macOS 需要 Xcode 命令行工具，Windows 运行时需要 WebView2。首次构建需要联网下载依赖。请让 Wails CLI 与 Go 模块使用同一版本。

从仓库根目录执行以下命令。若已安装对应版本的 Wails CLI，可跳过第一行。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
cd src
wails3 build
go test ./...
go vet ./...
npm --prefix frontend test
wails3 package
```

构建任务通过 npm ci 安装锁定的依赖，生成 TypeScript 绑定，执行 vue-tsc 检查并使用 Vite 打包。产物位于仓库根目录的 `tmp/bin/`。日常开发在 `src/` 运行 `wails3 dev`，多个项目同时开发时可通过 `WAILS_VITE_PORT` 调整默认端口 9245。

日常试用请打开 `release/TeXlet.app`。普通构建和打包只更新 `tmp/bin/`。本地提交后，在 `src/` 重新执行 `wails3 package` 和 `node build/promote.mjs` 才会更新当前验收包。历史批次保存在 `archive/`，同批复打与补包见[本地交付](docs/DELIVERY.md)。

编译核心目前仅供独立测试，尚未接入工作台。普通测试无需安装 TeX 或 Ghostscript。要在 Mac 上验证实际排版和裁切，请安装 XeLaTeX、amsmath、amssymb、xcolor 和 Ghostscript，在 `src/` 执行以下命令。两个开关可分别启用首轮排版测试和完整编译测试。隔离方案尚未完成，仅使用内置可信样例。

```sh
TEXLET_TEST_XELATEX=1 TEXLET_TEST_COMPILE=1 go test -count=1 -race -v ./internal/tex
```

| 平台 | 当前用途 | 构建和验证边界 |
| --- | --- | --- |
| macOS 13+ | P0 · ARM64 本机试用与原版对照 | 本机打包 TeXlet.app，临时签名，未经公证 |
| Windows x64 | P1 · 第二个正式支持平台 | Mac 可交叉编译 EXE，ZIP 打包与运行验收在 Windows 进行 |
| Windows ARM64 | P2 · 实验性 | 仅用于 Parallels Desktop 虚拟机 UI 检查，初期不承诺稳定性 |
| Linux | P3 · 暂缓 | 待具备验证环境后再评估 |

### 从 Mac 交叉编译 Windows

两个目标默认都生成 TeXlet.exe。在 `src/` 下分架构保存，避免后一次构建覆盖前一次。

```sh
set -e
for arch in amd64 arm64; do
  wails3 build GOOS=windows GOARCH="$arch"
  mkdir -p "../tmp/bin/windows-$arch"
  mv ../tmp/bin/TeXlet.exe "../tmp/bin/windows-$arch/"
done
```

交叉编译只验证构建。实际拖放、剪贴板、窗口行为和 PowerPoint 回读需要分别在目标环境测试。

## 使用和配置

按 ⌘N 新建公式，⌘W 关闭当前窗口。正文、导言区、撤销历史、公式参数和缩放按窗口独立。⌘/ 可切换行注释。在「设置 → 编辑」中修改并保存默认导言区后，仅新窗口使用新设置。

拖动或双击正文上方的小横线展开导言区。鼠标移入预览右下角可缩放，点击百分比复位。macOS 的「显示」菜单提供相同操作。按 ⌘⇧P 切换导言区，⌘+、⌘−、⌘0 缩放或复位预览，⌘, 打开设置。Windows 将 ⌘ 换成 Ctrl。

「设置 → 关于」显示版本和 Build。DEV 构建还显示构建时间及可用的 Git 短提交号，`-dirty` 表示构建时 src 内有未提交改动。同批次的小改动沿用 Build 号。

托盘默认关闭，关闭最后一个编辑窗口会退出应用。用户设置存放在系统配置目录下的 `io.github.texlet/settings.json`，正常窗口尺寸独立保存在同目录的 `window.json`。应用身份由 `src/app.json` 管理。Go 模块名为 `texlet.local/app`，独立于仓库地址。

## 项目资料

- [产品与工作流](docs/PRODUCT.md) · [路线图](docs/ROADMAP.md) · [LaTeXiT 功能对照](docs/FEATURE_PARITY.md) · [兼容性研究](docs/COMPATIBILITY.md)
- [工程架构](docs/ARCHITECTURE.md) · [界面约定](docs/UI_STYLE.md) · [组件速查](docs/COMPONENTS.md)
- [运行说明](docs/INSTALL.md) · [协作约定](AGENTS.md) · [模板初始化归档](docs/INITIALIZE.md) · [变更记录](CHANGELOG.md)

工程从 WailsDesktopStarter 0.1.0 初始化，本地交付工具同步自 0.1.1。保留 [GPLv3 许可全文](LICENSE)及[代码来源说明](NOTICE.md)。感谢 Pierre Chatelier 开发的 [LaTeXiT](https://www.chachatelier.fr/latexit/)。本地原版参考源码不随仓库分发。
