# TeXlet

TeXlet 是面向科研写作和演示文稿的独立桌面公式编辑器项目。首要目标是让用户能在 macOS 和 Windows 上取回 LaTeXiT 图片中的源码，修改公式后再放回 PowerPoint。

**当前为 0.1.0 DEV · Build 1 的工程基线。** 启动后可使用主页、组件示例和设置页。主页接受文件拖入并显示路径。公式编辑、编译和图片回读仍在规划中。示例程序无需安装 TeX。

## 从源码构建

准备 Go 1.26 或更高版本、Node.js 22.12+、npm 和 Git。macOS 需要 Xcode 命令行工具，Windows 运行时需要 WebView2。首次构建需要联网下载依赖。请让 Wails CLI 与 Go 模块使用同一版本。

从仓库根目录执行以下命令。若已安装对应版本的 Wails CLI，可跳过第一行。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
cd src
wails3 build
go test ./...
go vet ./...
wails3 package
```

构建任务通过 npm ci 安装锁定的依赖，生成 TypeScript 绑定，执行 vue-tsc 检查并使用 Vite 打包。产物位于仓库根目录的 `tmp/bin/`。日常开发在 `src/` 运行 `wails3 dev`，多个项目同时开发时可通过 `WAILS_VITE_PORT` 调整默认端口 9245。

| 平台 | 当前用途 | 构建和验证边界 |
| --- | --- | --- |
| macOS 13+ | 主要开发与原版对照平台 | 本机打包 TeXlet.app，临时签名，未经公证 |
| Windows x64 | Windows 主要目标 | Mac 可交叉编译 EXE，ZIP 打包与运行验收在 Windows 进行 |
| Windows ARM64 | 实验性 | 仅用于 Parallels Desktop 虚拟机 UI 检查，初期不承诺稳定性 |
| Linux | 后续目标 | 当前无专门构建任务 |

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

在「设置 → 外观」切换主题，在「设置 → 关于」查看版本。使用 ⌘/Ctrl + 1、2、3 切换示例页面。托盘默认关闭，关闭主窗口会退出应用。用户设置存放在系统配置目录下的 `io.github.texlet/settings.json`。应用身份由 `src/app.json` 管理。Go 模块名为 `texlet.local/app`，独立于仓库地址。

## 项目资料

- [产品与工作流](docs/PRODUCT.md) · [路线图](docs/ROADMAP.md) · [兼容性研究](docs/COMPATIBILITY.md)
- [工程架构](docs/ARCHITECTURE.md) · [界面约定](docs/UI_STYLE.md) · [组件速查](docs/COMPONENTS.md)
- [运行说明](docs/INSTALL.md) · [协作约定](AGENTS.md) · [模板初始化归档](docs/INITIALIZE.md) · [变更记录](CHANGELOG.md)

工程从 WailsDesktopStarter 0.1.0 初始化。保留 [GPLv3 许可全文](LICENSE)及[代码来源说明](NOTICE.md)。感谢 Pierre Chatelier 开发的 [LaTeXiT](https://www.chachatelier.fr/latexit/)。本地原版参考源码不随仓库分发。
