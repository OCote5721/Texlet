# TeXlet

TeXlet 是面向科研写作和演示文稿的独立桌面公式编辑器项目。先在 macOS ARM64 上验证从 PowerPoint 取回 LaTeXiT 公式、修改源码并放回幻灯片的完整流程，再完善 Windows x64 版本。

**0.1.0 DEV · Build 16 · LaTeX 语法分类与 One Dark Pro 高亮校准。** 首窗预填 `E=mc^2`。点击「LaTeX」或按 ⌘Enter，用本机 XeLaTeX 编译并预览裁切后的 PDF。编辑不会自动编译，关窗即丢弃该窗口的草稿和预览。

按 ⌘O 打开含 LaTeXiT 源码的单页 PDF，或将文件拖入工作台。macOS 支持 ⌘⇧V 粘贴公式 PDF，⌘V 仍粘贴文本。导入成功后，当前窗口恢复导言区、正文、模式、字号与前景色。导言区保持原来的开合状态与高度。按 ⌘Z 撤销导入，按 ⌘⇧Z 重做。如需单独编辑，先按 ⌘N。核对内容和来源后再手动编译。导入失败不会替换草稿。

在预览区右侧拖动滑块或点击加减按钮缩放，双击滑块复位。macOS 上 ⌘W 只关窗，关闭最后一窗后可按 ⌘N 或点 Dock 图标重开。关完所有公式窗口后，下一扇空白窗口从 TeXlet-1 开始编号。按 ⌘Q 退出。

编译成功后按 ⌘S 导出 PDF，macOS 还可按 ⌘⇧C 复制或从预览区拖出。默认使用透明背景的轮廓字体 PDF。「设置 → 导出」可切换普通 PDF、调整比例和添加白底。预览过期时仍导出图中那一次编译的结果。**PDF 默认嵌入编译时的正文和完整导言区，包含注释。** 接收者可以恢复这些内容。分享前如需关闭，请在「设置 → 导出」关闭「嵌入可编辑源码」，再重新导出或复制。此设置不会修改已经导出的文件。

在 macOS 上点击标题栏图钉左侧的时钟按钮，或按 ⌘⇧H 打开历史记录。默认只在复制、拖出或保存 PDF 成功后记录预览对应的公式。同一公式反复修改会保留多个版本，列表默认只显示最近使用的版本。可搜索正文、展开版本，点击「恢复」在新窗口继续编辑，仍需手动编译。要用当前草稿另做一条公式，按 ⌘⇧D 新建独立副本。

普通 PDF 和轮廓字体 PDF 均可由 TeXlet 回读，并已通过 LaTeXiT 2.16.6 组件互读检查。第三方软件可能重写图形并清除源码，已有一次 Mac PowerPoint 往返成功的用户反馈，其他版本与路径待验证。建议保留原始 PDF。

编译需要 XeLaTeX、amsmath、amssymb、xcolor 和 Ghostscript。应用会自动探测，找不到时可在「设置 → 编译」中选择或填写完整路径。缺少工具仍可编辑。**系统沙盒尚未启用，只编译可信的正文与导言区。**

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

普通测试无需安装 TeX 或 Ghostscript。在 `src/` 执行以下命令，验证实际排版、裁切、桌面编译服务及预览。装有 xeCJK 和 FandolSong 的环境可额外设置 `TEXLET_TEST_CJK=1`，验证中文混排和矩阵并发编译。

```sh
TEXLET_TEST_XELATEX=1 TEXLET_TEST_COMPILE=1 go test -count=1 -race -v ./...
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

按 ⌘N 新建公式，⌘W 关闭当前窗口。点击标题栏的图钉可让当前窗口保持在其他普通窗口上方，再次点击即可取消。新窗口默认不置顶，退出后不记忆置顶状态。正文、导言区、撤销历史、公式参数和缩放按窗口独立。⌘/ 可切换行注释。

在「设置 → 模板」管理多套导言区。左侧可新增、复制、删除和排序，右侧编辑名称及源码。选好「新建公式使用」后点「保存」。升级时保留原有默认导言区，包括主动留空的内容。新默认值只影响后续新建的公式。

按 ⌘⇧P 展开导言区，点击左上角菜单可切换模板，或将当前导言区另存为模板。切换后按 ⌘Z 可撤销。导入 PDF、恢复历史和创建副本时沿用各自的源码，不自动套用新默认值。

「设置 → 编译」直接显示探测结果。手动输入完整路径后按回车或移开焦点，也可点「选择…」。有效路径自动保存。「重新自动探测」会将找到的工具切回自动模式，找不到的工具保留已保存的路径。

「设置 → 常规」可指定新窗口的模式、字号和颜色，初始为 Display、20 pt、黑色。可用色块或输入六位十六进制值设置颜色。可选 Auto 自动判断模式，编译仍需手动触发。点击具体模式会退出 Auto，再点一次已开启的 Auto 会固定当前推断结果。

「设置 → 外观」可缩小编辑区、自定义预览背景、按公式颜色自动调整对比度，或让超出画布的公式自动缩小。默认保留等分布局、主题纸张色和 100% 预览。手动缩放后双击滑块或按 ⌘0 恢复默认预览方式。

在正文、导言区或模板中输入 `\fra` 可选择分式。用 ↑↓ 选择，Tab 或回车接受，Tab 和 ⇧Tab 在参数间移动，Esc 关闭候选。输入 `\begin{pm` 可同时补齐 pmatrix 的起止行。自动提示默认从反斜杠后的第二个字母开始，可在「设置 → 编辑」关闭。手动补全按 ⌘J，Windows 按 Ctrl+J。补全不会启动编译。

标题栏的自动补全按钮只切换当前窗口，不影响其他窗口或 ⌘J 手动补全。新窗口沿用「设置 → 编辑」中的自动提示偏好，初始为开启。修改全局开关时已有窗口也会跟随。嵌套补全时，Tab 先移出内部命令，再继续外层参数。

「设置 → 编辑」可让编辑区跟随应用或固定使用浅色、深色，分别选择明暗两套语法配色。TeXlet、One Dark Pro、GitHub、Dracula、Tokyo Night、Catppuccin 均为内置配色，按编辑区背景调整。字体、字号、当前行高亮和配色只改变源码显示。

深色 One Dark Pro 的数学高亮参照 VS Code 中的 LaTeX Workshop。例如在 Display 下输入 `\frac{\alpha+x_1}{\sqrt{2}}`，反斜杠为橙色，frac 和 sqrt 为蓝色，alpha 为绿色，变量和花括号为金色。Align 按 align* 环境着色，Text 根据正文的数学定界符和环境切换。编辑区背景仍由「编辑器外观」控制。不同扩展版本、额外的括号着色以及自定义宏可能产生差异。

默认自动配对圆括号、方括号和花括号，选中文本后输入左括号可包裹选区。按 ⌥ 点击可添加光标，Windows 使用 Alt。Tab 默认插入两个空格，可改成制表符。选中多行后可用 Tab 和 ⇧Tab 调整缩进。按 Esc 再按 Tab 可移出编辑区。

「设置 → 导出」可在缩放后给四边分别加留白，默认均为 0 pt。留白不改变预览，保存、复制和拖出使用相同的尺寸。

「设置 → 历史」可改为每次编译成功时记录，也可关闭。**本机历史以明文保存正文、完整导言区（含注释）、模式、字号、颜色和缩略图，即使关闭 PDF 源码嵌入也会记录。** 默认不限期，设置保留天数后按各版本最近使用时间清理。关闭记录会保留已有历史，仍按期限清理。可从历史窗口删除某个版本、整组或全部记录。

每个新窗口有独立的公式 ID。恢复旧版或导入保留 ID 的 TeXlet PDF 会延续该组。新建副本或导入没有 ID 的旧图会分配新 ID。同一窗口直接改写正文仍沿用原组。重复使用同一组中完全相同的正文、导言区、模式、字号与颜色只更新时间。

编译时点击「取消」可中止任务。修改公式后保留上次结果并标记过期。出错时可展开「详情」查看日志，点击「定位」选中对应的导言区或正文行。

拖动或双击正文上方的小横线展开导言区。拖动预览右侧滑块缩放，双击复位。macOS 的「显示」菜单提供相同操作。按 ⌘⇧P 切换导言区，⌘+、⌘−、⌘0 缩放或复位预览，⌘, 打开设置。Windows 将 ⌘ 换成 Ctrl。

「设置 → 关于」显示应用名称、版本、渠道和 Build。点击 GitHub 可在系统浏览器打开仓库，点击「开源协议」可离线阅读 GPLv3。DEV 构建的时间与 Git 短提交号见 release/BUILD_INFO.md，`-dirty` 表示构建时 src 内有未提交改动。同批次的小改动沿用 Build 号。

托盘默认关闭。Windows 关闭最后一个编辑窗口时退出，macOS 保持运行。用户设置存放在系统配置目录下的 `io.github.texlet/settings.json`，正常窗口尺寸独立保存在同目录的 `window.json`。应用身份由 `src/app.json` 管理。Go 模块名为 `texlet.local/app`，独立于仓库地址。

## 项目资料

- [产品与工作流](docs/PRODUCT.md) · [路线图](docs/ROADMAP.md) · [LaTeXiT 功能对照](docs/FEATURE_PARITY.md) · [兼容性研究](docs/COMPATIBILITY.md)
- [工程架构](docs/ARCHITECTURE.md) · [界面约定](docs/UI_STYLE.md) · [组件速查](docs/COMPONENTS.md)
- [运行说明](docs/INSTALL.md) · [协作约定](AGENTS.md) · [模板初始化归档](docs/INITIALIZE.md) · [变更记录](CHANGELOG.md)

工程从 WailsDesktopStarter 0.1.0 初始化，本地交付工具同步自 0.1.1。保留 [GPLv3 许可全文](LICENSE)及[代码来源说明](NOTICE.md)。感谢 Pierre Chatelier 开发的 [LaTeXiT](https://www.chachatelier.fr/latexit/)。本地原版参考源码不随仓库分发。
