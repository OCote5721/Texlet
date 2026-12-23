# TeXlet 架构

## 已实现的桌面基线

Go 模块 `texlet.local/app` 使用 Wails 3.0.0，前端为 Vue 3、TypeScript 和 Vite。macOS 启用 CGO 与 AppKit，Windows 关闭 CGO，使用 WebView2。单实例应用支持多个公式编辑窗口和一个可复用的设置窗口，托盘关闭。以下路径相对仓库根目录或 src。

### 从启动读到页面

1. `src/main.go` 通过 go:embed 读取 app.json。系统配置根目录由 os.UserConfigDir 返回，子目录采用应用标识符。读取配置后创建单实例应用、WebView、系统菜单及可选托盘。
2. `src/frontend/src/main.ts` 根据 URL 装载主窗口或 Windows 托盘浮窗。App.vue 通过 bridge.ts 访问 DesktopService，获取应用信息和设置。托盘窗口只加载 TrayMenu.vue。
3. `src/frontend/src/views/` 提供工作区和设置视图。App.vue 以 ?settings 区分设置窗口。组件共享 platform 注入及 CSS 变量。设置界面把更改发给 App.vue，保存成功后更新界面。Go 同步原生外观并广播 settings:changed。WorkspaceView 挂载时通过 useFormula.ts 复制一次默认导言区、模式、字号和颜色。每份临时草稿及其模式、字号、颜色和缩放只在当前 WebView 内存中维护。正文与导言区各有自己的 CodeMirror EditorState，折叠不销毁历史。首窗只预填源码。
4. `src/settings.go` 用默认值补齐旧记录，检查模式、字号、颜色、主题、导出格式及比例后向同一目录临时文件写入，刷新并替换 settings.json。失败时保留旧状态并在界面提示。配置损坏时使用默认值，在用户主动保存前不重写原文件。

### 平台边界

| 入口 | 职责 |
| --- | --- |
| desktopservice.go | 显示设置、同步外观、系统菜单、确认弹窗的 Go 绑定 |
| toolbar_darwin.go / .m | 使用 AppKit 恢复主窗口外框尺寸、切换主题并管理原生标题栏图钉 |
| menu_darwin.go / .m | NSMenu 和 NSAlert。确认结果通过 cgo.Handle 返回 |
| frame_windows.go / WindowsCaption.vue | 仅公式窗口使用自绘标题栏，通过 Wails 切换置顶、最小化、最大化与关闭。设置窗口保留系统标题栏 |
| toolbar_windows.go | 按系统能力和透明度配置启用 Mica，回退实色背景 |
| tray.go 与 tray_* | 单击显示主窗口，菜单可打开设置，退出调用应用退出入口 |
| tray_windows.go | 独立的 Acrylic 浮窗、焦点收起和屏幕边缘定位。按住 Shift 右击可使用原生托盘菜单 |

window.go 管理编辑窗口列表和本次进程内单调递增的编号。每个编辑窗口有单独的 URL 参数 editor 和名称，首窗编号为 1。macOS 显示菜单通过 DispatchWailsEvent 定向发送到活动编辑窗口，设置窗口不接收编辑操作。关闭设置只隐藏它，关闭编辑窗口只丢弃对应草稿。最后一个编辑窗口关闭时按托盘策略隐藏或退出，退出时保存最近一次正常调整的窗口尺寸至 window.json。

置顶状态属于单个窗口，不写入用户设置。macOS 通过 NSTitlebarAccessoryViewController 安装图钉并切换普通与浮动层级。Windows 通过 Wails SetAlwaysOnTop 切换。新窗按可用屏幕范围和已置顶窗口的位置减少遮挡。存在可见的置顶公式窗口时，设置窗口只在获得焦点期间临时提高层级。

### 生成物与开发模式

- `wails3 dev` 由 build/config.yml 驱动。Go 开发构建使用 assets_dev.go，前端由 Vite 提供。macOS 开发 bundle 额外允许本地网络。更改 app.json 后重启开发进程。
- `wails3 package` 通过 Taskfile.yml 分发到平台任务。build/Taskfile.yml 安装 npm 依赖、生成 Wails 绑定并编译前端。production 构建用 assets_production.go 嵌入 dist。
- build/metadata.mjs 读取 app.json，在产物目录生成 plist 或 Windows 资源数据，不要将生成结果回填到源码。Windows 的 syso 按架构生成并由 Git 忽略。
- build/project.mjs 统一校验应用身份。DEV 渠道由 build/stamp.mjs 生成 Go 链接参数，构建时间及可用的 Git 短提交号保留在交付记录中。关于页展示品牌、版本、渠道、Build 和两个链接。GitHub 通过系统浏览器打开，开源协议由 Vite 直接从仓库根目录的 LICENSE 嵌入。打包后按平台记录实际可执行文件的 SHA-256，macOS 在签名后取值。
- build/promote.mjs 核对打包记录与当前源码，准备并验证本地交付包。新批次归档上一批，同一 Build 可补包或指定替换。详见[本地交付](DELIVERY.md)。

## 工作台模式识别（Step 3.4）

`useFormula.ts` 将用户选择和实际模式分开。编辑器在本地同步判断正文，提交编译时只把具体模式写入快照。无需在每次按键时调用 Go 服务。关闭 Auto 时固定当前推断结果，点击具体模式可直接退出 Auto。代码高亮与编译请求共用同一实际模式。新窗口的 `defaultMode` 可为 Auto 或具体模式，`defaultSize` 与工作台同为半点步长，`defaultColor` 为 `#RRGGBB`。

按 LaTeXiT 2.16.6 `MyDocument.m` 1320–1374、2382–2406 的顺序检查原始正文。成对美元符号内含非空内容、`\[...\]` 或同名成对环境优先选 Text，然后由 `&` 或 `\\` 选 Align，其余为 Display。环境名用扫描匹配，避免未闭合输入带来的正则回溯。此规则不解析注释、转义或环境是否必须在数学模式下运行。Inline 仅手选。

## XeLaTeX 首轮排版

`internal/tex` 可脱离 Wails 单独测试。XeLaTeX 可执行路径与排版输入分开传递。显式路径必须为绝对路径，缺省时查找 PATH，macOS 也检查 `/Library/TeX/texbin/xelatex`。保留符号链接名，子进程搜索路径包含该程序所在目录，以便找到 xdvipdfmx。

每次排版生成独立工作目录。默认关闭 Shell Escape 和首行格式选择，最长 20 秒，调用方可提前取消。macOS 使用独立进程组，Windows 暂只取消直接子进程。仅返回最近 128 KiB 进程输出，PDF 读入上限为 32 MiB，返回后清理目录。这些限制未覆盖磁盘和内存用量，也未实现系统沙盒。只允许可信测试输入。

模式与 LaTeXiT 2.16.6 的包装约定对照，参考 `LaTeXProcessor.m` 第 1005–1076 行。Display 和 Inline 额外用单行盒子阻止自动折行，Align 使用 align*，Text 保留正文。临时纸面为 2400 × 792 bp，保持原栏宽。XeTeX 位置记录与 xdvipdfmx 输出使用相同的纸面坐标，避免 A4 等文档选项改变基线。单行末尾记录 XeTeX 位置，检查行尾是否超出实验纸宽，并给出距原始页底的基线。该检查无法覆盖所有字形越界。Align 与 Text 不指定单一基线。

当前通过 XeLaTeX 日志判断单页，检查输出文件头。主文档的文件行号映射回导言区、正文或生成代码，外部宏包错误保留日志。Typeset 返回原始 PDF、实际生效的 LaTeX 字号和可选基线。

### 单页公式裁切（Step 3.2）

`internal/tex.Compiler.Compile` 只处理主动提交的可信源码。Ghostscript 路径可由调用方传入绝对路径，缺省时在 PATH 查找。macOS 还检查 /opt/homebrew/bin 和 /usr/local/bin，Windows 使用控制台版。测量只读取本次排版的 PDF，使用独立临时目录和 10 秒超时，显式计入白色图形。空白、多页、无效坐标或触及页面边缘时返回错误，不交付部分结果。

pdfcpu 使用无状态配置，在原内容流前后加入变换并同步更新 MediaBox、CropBox。保留原字形和矢量绘制。当前仅支持预期纸面的单页文档，拒绝旋转、非标准页框、UserUnit、批注及链接。输出单边上限为 14400 bp。qpdf 仅用于开发对照，不属于运行时依赖。

缩放系数为目标字号除以实际字号。四边保护余量取 0.5 bp 和 0.04 bp 乘缩放系数中的较大值。单行基线按 `(原页基线 − 墨迹下界) × 缩放系数 + 保护余量` 换算，允许基线在可见区域之外。返回的 Artifact 保存本次正文、导言区、模式、颜色、字号及最终 PDF 尺寸。此阶段输出保留字体，转曲由导出层处理。兼容元数据留待 Step 4.4。

### 工作台预览（Step 3.3）

`compile.go` 使用 Wails 上下文中的调用窗口查找会话。每窗同一时间只运行一个任务。提交时冻结修订号和源码参数，工具路径取自本机设置。关窗取消对应任务，应用退出等待清理完成。仅成功生成预览后替换该窗口的 PDF 和输入快照。`useCompilation.ts` 根据修订号标出过期结果，抑制旧版本的定位信息。

Ghostscript 从裁切后的 PDF 渲染透明 PNG，避免依赖系统 PDF 插件。100% 时每个 PDF bp 对应 1 个界面像素。通常按 576 dpi 渲染，超大公式根据 8192 像素单边和约 420 万像素总量下调分辨率。预览渲染限时 10 秒，PNG 数据上限 20 MiB。临时目录按阶段释放，原 PDF 保留在 Go 内存中。缩放仅改变显示尺寸。

**隔离实验**　在 macOS 27.0.1 ARM64、TeX Live 2025 和 Ghostscript 10.08.0 环境下，单独用 `sandbox-exec` 对测试进程限制外连和一个模拟私人目录。对照组可读测试文件、可连接本机回环端口，限制组两项均返回 EPERM。相同限制下，桌面服务测试的 xeCJK、FandolSong、矩阵、白字、诊断和取消均通过，未残留 texlet 临时目录。实验只验证指定资源，不覆盖其他用户文件和完整系统权限。开发包未加载实验策略，仍限可信源码。

## 编译核心的目标架构

**单进程、多窗口。** Go 主进程共享编译调度、全局偏好、文件转换与系统交互。每个编辑窗口有独立会话。Vue 负责输入、预览、快捷键和焦点，不持有其他窗口的草稿。未来的编译进程只处理单次请求。业务逻辑放入可独立测试的 Go 包，Wails 绑定只暴露界面需要的操作。

| 数据 | 生命周期 | 责任 |
| --- | --- | --- |
| Equation | 可持久化 | 正文、完整导言区、模式、字号、颜色、引擎偏好。编译时取快照 |
| Artifact | 对应一次成功编译 | 输入快照、裁剪后的 PDF、物理尺寸与基线。可缓存派生导出文件 |
| EditorSession | 每个窗口独立 | 草稿、修订号、当前任务、最近结果、错误及撤销上下文 |

**一致性示例。** 用户编译了 `x^2` 后把草稿改为 `x^3`，预览仍属于前一次编译。拖出旧结果时，嵌入的源码必须是 `x^2`。界面标出预览已过期。迟到的编译结果不能覆盖更新的结果，也不能发给另一窗口。

### 手动编译流程

1. 用户触发编译时对公式取快照。编译接口接收可取消的上下文和输入快照，返回产物或可读的诊断信息。首个实现优先调用已安装的 XeLaTeX。
2. 为任务分配独立临时目录。生成完整文档，编译为 PDF，精确裁剪并记录基线。导言区和正文各自从第 1 行编号，Go 生成文档时记录各段行号范围，将编译诊断映射回相应区域和行号。自动生成的包装代码单独标识。关闭会话时取消任务，待预览与拖放不再引用产物后清理。
3. Build 6 按窗口给每次成功结果分配编号。保留裁切 PDF，按格式、比例、白底和 Ghostscript 路径缓存一份派生 PDF。pdfcpu 应用缩放及白底，轮廓格式再用 Ghostscript pdfwrite 转曲。默认 100% 透明时直接用导出结果渲染预览。其他比例或白底只应用于输出。转曲失败时仍可预览原页，导出时提示错误。
   文件保存、macOS 复制和拖出共享相同设置下的输出字节。窗口关闭时取消准备任务。拖出时通过 NSPasteboardTypePDF 提供数据，并用 NSFilePromiseProvider 按需写入目标目录。后续将于图形变换完成后写入兼容元数据。
4. 编译失败保留草稿与最近的成功结果，错误提示与日志可复制。没有成功结果时不允许导出。

### PDF 导入（Build 8）

系统打开面板或原生拖放提供本地路径。macOS 还接受剪贴板和拖放中的 PDF 数据。Windows 通过 Wails 接收文件。前端只能请求打开面板或粘贴，不能指定任意读取路径。

`internal/latexit.Read` 只读未加密的单页 PDF。文件上限 32 MiB，同时最多两次解析，传给 pdfcpu 的上下文超时为 5 秒。依次检查页面内容、批注、LEE 字段和 XML 元数据。图形载荷在解压前检查摘要和声明长度，解压限制为 1 MiB。二进制 plist 限制对象数、嵌套深度和展开量，旧归档只取允许的字段，不实例化归档中的类。

解析成功后仅将正文、导言区、模式、字号和 RGB 前景色放入新窗口的会话。前端按调用窗口一次性领取草稿。文件路径、PDF 内容及程序参数均不传入编译队列，导入不会生成预览、覆盖设置或触发编译。失败由原窗口提示。

### 进程隔离与依赖

导入时只解析数据，限制文件大小、解压量和解析深度。引擎可执行文件及参数由本机受控配置决定。默认关闭 Shell Escape，设置超时与资源限制，允许取消整个任务进程树。独立临时目录和关闭 Shell Escape 仍不足以隔离不可信 TeX。

后续分别评估 macOS XPC 服务与 App Sandbox、Windows AppContainer 配合 Job Object、Linux 命名空间方案。验证 TeX 宏包、字体、缓存的最小权限访问，以及网络和私人文件隔离。验证完成前只编译可信输入。按需随应用分发辅助工具，锁定其来源、版本、许可与校验信息。基线不附带 TeX 发行版或 PDF 工具。
