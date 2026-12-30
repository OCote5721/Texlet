# LaTeXiT 兼容性研究

**状态** 截至 Build 27，已验证 PDF、PNG、JPEG、TIFF、SVG 和 MathML 的 TeXlet 自读与 LaTeXiT 2.16.6 组件互读。用户反馈在 Mac 上的 PDF 经 PowerPoint 往返可保留信息。具体 Office 版本、保存重开步骤与各插入路径未分别核实。文件可见、元数据可读、在原版中可重新编辑是三项独立结果。

## Windows 与 Office 验收记录

截至 Build 31，Windows x64 只完成交叉编译。下列路径均待实测。既有 macOS 测试与用户反馈单独保留。具体轮次见 [Windows 专项清单](WINDOWS.md)。

| 路径 | 待核对结果 |
| --- | --- |
| Windows TeXlet → 文件 → Windows TeXlet | 逐格式记录预览、源码、导言区和样式恢复，导入保持手动编译 |
| LaTeXiT 2.16.6 ↔ Windows TeXlet | 按方向记录文件互读。分别注明组件测试与原版应用实际打开的结果 |
| Windows TeXlet → Windows PowerPoint → Windows TeXlet | 分别经插入文件、粘贴和拖放，保存 PPTX、关闭并重开，取回并修改公式 |
| macOS ↔ Windows PowerPoint | 双向测试同一份 PPTX，记录原始格式、实际媒体、剪贴板载体及源码保留情况 |

每条结果注明 Build、Windows 与 Office 版本、架构、输入格式和操作路径。分别记录画面、源码恢复、重新编辑和放回幻灯片的结果。若 PDF 被转换为 EMF、SVG 或位图，记录实际载体及丢失信息的步骤。

## 参考版本

以 [LaTeXiT 官方下载页](https://www.chachatelier.fr/latexit/latexit-downloads.php?lang=en) 的 2.16.6 源码为基准。压缩包 SHA-256 为 `056a3790ec3944b3848664bf6bfff7fb29d03ef10fffa3780382dec26ca82797`。本地可将解压后的源码目录放在 `references/LaTeXiT-2.16.6/`。该目录由 Git 忽略，正常构建无需下载。

## Build 27 · EPS 与 SVG

macOS ARM64 本地测试，TeXlet 导出 EPS 后可读回源码和预览。破坏预览注释后仍能恢复公式。旧文件维持源码回读。未验证 LaTeXiT 或 Office 读取此扩展。SVG 转换使用 pdftocairo 的 -noshrink 和 -nocenter。对 10、16、20、22.5、24、30 pt 的 E=mc²，以 8 倍采样对比 rsvg-convert 与轮廓 PDF 的笔画范围，宽高差均在 1 像素内。20 pt 均为 599 × 142 像素。此项未测 WebView 显示。

## Build 26 · SVG 与 MathML 导入预览

- **TeXlet 自读**　macOS ARM64，隔离实例打开带源码的 SVG 和 HTML，均显示蓝色 E=mc²。检查了 125% 缩放、撤销、重做及原件格式标记。导入未触发编译。MathML 原件复制到独立剪贴板后与输入文件逐字节一致。自动化另测含分式、根号、求和与矩阵的透明及白底 SVG，均读出 193.12 × 63.208 pt。脚本、外部引用和超限的图形只恢复源码。
- **原版组件样本**　重用 Build 23 由 LaTeXiT 2.16.6 的 annotateData 写入元数据的 SVG 与 HTML，TeXlet 能从两者恢复源码并生成预览。图形和 MathML 本身由 TeXlet 输出。原版独立生成的不同结构仍需分别取样。
- **范围**　SVG 使用路径和基础图形，MathML 由系统 WebView 排版。两者的 PowerPoint 往返、外部应用拖放及 Windows 显示仍待验。EPS 仅提取源码注释。

## Build 25 · macOS PDF 绘制比例

Build 24 的预览测试只验证了页面尺寸和可见像素，漏掉了笔画在页面中所占的比例。macOS ARM64 上，Core Graphics 将小页面按原始点数居中绘制在高分辨率位图里，导致显示时再次缩小。Build 25 先按页面点数处理裁切与旋转，再显式缩放到目标像素尺寸。此修改仅影响显示。

对同一份 85.2 × 20.93 pt 的公式样本，普通 PDF 和 RTFD 附件在 682 × 167 像素的预览中，笔画范围由 85 × 21 恢复到 675 × 160 像素。轮廓 PDF 和 PNG 的笔画范围分别为 675 × 160 和 674 × 160 像素。回归测试覆盖实际公式的笔画占比、非零裁切原点、90° 旋转与缩小采样。

macOS 文件选择器按扩展名查询所有匹配的系统类型，包含文件包类型 `com.apple.rtfd`。只按普通数据类型查询时，RTFD 会变灰。隔离实例通过 ⌘O 打开普通 PDF、轮廓 PDF、RTFD 和 PNG，均在 100% 显示清晰公式。用专用拖放板的文件 URL 测试了这四种输入的原生拖入入口，未完成 Finder 跨窗口拖放实测。

## Build 24 · 导入预览

- **TeXlet 自读。** macOS ARM64 以 XeLaTeX 生成两种 PDF、PNG、JPEG、TIFF 和 RTFD，重新导入后检查像素、物理尺寸、原始字节和窗口隔离。RTFD 比较的是 PDF 附件。导入原件与已编译预览互不覆盖。关闭嵌入时不直接转发带源码的原件。
- **原版样本。** LaTeXiT 2.16.6 的普通及轮廓 PDF 和原版组件写入元数据的 PNG、JPEG、TIFF 均可在 TeXlet 中恢复预览。原版 JPEG 的 JFIF 单位可能为 0，回退到 EXIF 中的 300 dpi 后显示尺寸与对应 PDF 相符。本批未改动导出元数据编码。
- **桌面操作。** macOS ARM64 隔离实例从专用剪贴板粘贴 PNG，缩放到 125%，撤销再重做恢复同一比例。导出 PNG 与原件逐字节一致，切换轮廓 PDF 提示先编译。手动编译后原件标记消失。独立剪贴板检查包括富文本与 PDF 并存的情况。
- **待验。** 尚未实测跨应用拖放、PowerPoint 往返及 Windows 运行。Build 24 的 SVG、MathML、EPS 和纯文本只恢复编辑内容。

## Build 23 · SVG、EPS、正文、MathML 与 RTFD

- **参照 LaTeXiT 2.16.6。** `LaTeXProcessor.m` 2478–2527、2761–2793、2880–2903 涵盖 EPS 转换、文本选项以及 SVG 和 MathML 注释。`LatexitEquation.m` 1840–1879、2935–2982 处理两种注释和 RTFD 附件。TeXlet 文本仅输出正文，RTFD 以 PDF 自然尺寸插入，未复刻富文本基线偏移。
- **TeXlet 自读。** macOS ARM64，XeLaTeX 编译后逐项检查开关嵌入、导出文件和回读结果。SVG 为路径，EPS 的源数据放在私有 DSC 注释中。导入只读注释，不执行 PostScript。MathML 使用 HTML 中的 blockquote 和 math，移除 KaTeX 自带的 TeX 注解。纯文本按 UTF-8 正文打开。RTFD 仅取单份普通 PDF 附件。导入均需手动编译。
- **原版组件互读。** 本机 LaTeXiT 2.16.6 的 CreateEquations.action 从 TeXlet SVG 和 HTML 中读出多行正文、Unicode 注释、导言区、Display、22.5 pt 和前景色。反向用原版组件从 PDF 提取元数据，再由 annotateData 写入无注释 SVG 和 HTML，TeXlet 读回两份样本的公式、导言区、22.5 pt 和 #336699。未验证原版对 EPS、RTFD、纯文本的回读。
- **macOS 与 PowerPoint。** AppKit 读出了 RTFD 包和专用剪贴板富文本中的原始 PDF。五种新增格式通过独立剪贴板检查。TeXlet 从 RTFD 剪贴板的 PDF 副本回读，不解档第三方独立的扁平 RTFD。尚未实测新格式的跨应用拖放和 PowerPoint 往返。

## Build 22 · JPEG、TIFF 与单次格式选择

- **原版行为。** LaTeXiT 2.16.6 的 MyImageView.m 第 179–214、909–955 行提供复制格式子菜单，选项只覆盖本次复制。TeXlet 将同样的选择方式用于文件导出。LaTeXProcessor.m 第 2528–2600、2800–2841 行及 LatexitEquation.m 第 1810–1835 行使用 EXIF UserComment。
- **TeXlet 自读。** macOS ARM64 测试真实排版后切换三种位图，检查像素尺寸、背景、正文、导言区、模式、字号、颜色、公式 ID 和关闭嵌入的结果。嵌入前后解码像素一致，默认 PDF 缓存未改变。系统读取 JPEG 和 TIFF 分辨率均为 300 dpi，JPEG 无透明通道，透明 TIFF 含透明通道。
- **原版组件互读。** 本机 LaTeXiT 2.16.6 的 CreateEquations.action 通过 initWithData:sourceUTI:useDefaults: 读出 TeXlet 生成的 JPEG、TIFF 的多行正文、Unicode 注释、导言区、Display、22.5 pt 和前景色。反向使用原版组件提取 PDF 元数据并写入两种干净位图，TeXlet 均读出公式和样式。
- **PowerPoint。** 尚未验证跨应用拖放和 JPEG、TIFF 在 Office 保存重开后的元数据保留情况。

## Build 21 · 可编辑 PNG

- **载体。** LaTeXiT 2.16.6 的 LaTeXProcessor.m 第 2544–2558、2800–2841 行和 LatexitEquation.m 第 1417–1462、1810–1835 行使用 EXIF UserComment。实测 macOS ImageIO 写入 eXIf，注释以 ASCII 标记开头。Base64 内是大端长度、zlib 和 NSKeyedArchiver 二进制 plist。正文和导言区是 NSAttributedString，前景与背景是 NSColor。
- **TeXlet 自读。** macOS ARM64 上测试五种模式、Unicode、多行、透明和白底、公式 ID、缩放与留白。真实 XeLaTeX 和 Ghostscript 输出在 144、300、600 dpi 下检查像素尺寸、pHYs 分辨率、背景和嵌入开关。关闭嵌入后未检出源码，开关不改变图像数据。
- **原版组件互读。** 本机 LaTeXiT 2.16.6 的 CreateEquations.action 通过原版元数据提取、压缩和 annotateData:ofUTI:withData: 写入 PNG，TeXlet 回读了正文、导言区、22.5 pt、Display 和前景色。反向由原版 initWithData:sourceUTI:useDefaults: 读取五份 TeXlet PNG，观察到对应的五种模式、中文与非 BMP 字符、导言区、字号和前景色。未调用完整原版界面。
- **保存与剪贴板。** macOS ARM64 隔离实例编译示例后切换到 PNG，保存和专用剪贴板取回的文件逐字节一致。另一窗口粘贴恢复正文后未自动编译。原版组件也读出了保存结果。
- **PowerPoint。** 尚未验证 PNG 跨应用拖放和保存重开后是否保留 EXIF。普通无源码 PNG 不支持还原公式。

## Build 12 · 可编辑 PDF 中的公式 ID

- **TeXlet 自读。** macOS ARM64 上复测 Build 11 的 40 份组合。20 份开启嵌入的 PDF 恢复相同的公式 ID、正文、导言区、模式、字号和颜色。其余 20 份未检出源码。qpdf、字体检查通过，20 对开关样本渲染像素一致。
- **原版组件互读。** LaTeXiT 2.16.6 的 CreateEquations.action 读出 20 份带源码的公式，关闭嵌入的 20 份未识别到公式。与 Build 10 同样，将读出的内容用原版组件重新标注到无元数据的图形上。TeXlet 能从全部 20 份恢复正文、导言区、模式、字号和前景色，均未读到 TeXlet 的公式 ID。此流程未调用原版界面重新排版。
- **专用剪贴板。** 在 macOS 隔离测试实例中，独立副本编译、复制 PDF、在另一窗口导入、修改后再编译复制，版本归入副本所在组，原公式仍单独成组。
- **PowerPoint。** 本轮未验证跨应用拖放、保存重开或 Office 是否保留公式 ID。此前的用户反馈涉及公式内容。

## Build 11 · 导出留白与导入布局

- **文件与自读。** 在 macOS ARM64 上沿用 Build 10 的 40 份样本组合，追加上 3.5、右 4、下 6、左 8 个 PDF 点的留白。qpdf 和字体检查通过。576 dpi 下，相比无额外留白的样本，页面宽高分别增加 96、76 像素，笔画边界向右 64、向下 28 像素。20 对源码开关样本的渲染像素一致。TeXlet 读回开启嵌入的 20 份，关闭的 20 份均提示无源码。
- **原版读取。** LaTeXiT 2.16.6 的 CreateEquations.action 读取以上文件，20 份含源码的样本均恢复公式及样式，含基线时按缩放后加底边留白核对。关闭的 20 份未检出公式。此轮只重测原版读取方向。
- **桌面操作。** 隔离实例使用专用剪贴板复制和导入，确认导言区保持折叠或保持展开高度 100 px，撤销可回到原稿。未在 Build 11 重测 PowerPoint。

## Build 10 · PDF 读写

在 macOS 27.0.1 ARM64 上以本机 XeLaTeX、Ghostscript 和 LaTeXiT 2.16.6 的 CreateEquations.action 进行验证。对照 LaTeXProcessor.m 577–699、LatexitEquation.m 252–301、396–431、464–499、1056–1179、1464–1518。原版图形写入器使用 `bkColor`，读取器查找 `backgroundColor`，TeXlet 在同一字典中同时提供两者。

- **样本与显示。** Display、Inline、Text、Align、Auto 五组可信输入，含中文和数学字符注释、彩色公式、多行与 22.5 pt 字号。每组分别导出普通、轮廓字体 PDF，各用 100% 透明与 150% 白底两种配置，分别开关源码嵌入，共 40 份。全部通过 qpdf 检查，轮廓版无字体。每对开关样本在 576 dpi 下用 pdftocairo 渲染，20 对 RGBA 像素逐字节一致。
- **TeXlet 自读。** 20 份启用嵌入的文件恢复正文、导言区、模式、字号和前景色。20 份关闭嵌入的文件均提示无源码，未检出 TeXlet 写入的元数据。关闭开关仅控制 TeXlet 生成的载荷，不清除用户自行通过 TeX 插入的数据。
- **原版组件互读。** 用原版 LatexitEquation 读取 20 份启用嵌入的文件并构造公式对象，核对源码、模式、字号、颜色、背景与基线。原版对关闭嵌入的 20 份未检出公式。再将原版读到的内容交给 LaTeXProcessor 写入对应的无元数据图形，TeXlet 对这 20 份重新写入的文件均恢复了正文、导言区、模式、字号和前景色。该流程没有调用原版界面重新排版。
- **桌面操作。** 在隔离实例中编译 `E=mc^2` 后将草稿改为 `E=mc^2+1`。复制过期预览并经专用剪贴板粘贴回当前窗口，恢复编译时的正文，撤销后回到编辑后的草稿。关闭嵌入并重新复制，TeXlet 和原版读取组件均未检出可编辑源码。导入未自动编译。
- **未覆盖。** 未验证两款正式应用界面的跨应用拖放、第三方重写 PDF 或 PowerPoint 保存重开往返。PNG 结果见 Build 21。

## Build 8 · LaTeXiT PDF 导入

对照 LaTeXiT 2.16.6 的 LaTeXProcessor.m 290–724、Compressor.m 62–78、LaTeXiTSharedTypes.h 11 起和 LatexitEquation.m 647–758。在 macOS 27.0.1 ARM64 上完成以下检查。

- **原版写入，TeXlet 读取。** 调用本机 2.16.6 的 CreateEquations.action 中的 LaTeXProcessor，给测试用普通与轮廓字体 PDF 添加公式数据。两种 PDF 分别启用和关闭透明元数据。四份基础样本恢复了 `E=mc^2`、中文导言区、Display、20 pt 和 `#336699`。另将六种模式与这四种输出组合，24 份样本均按预期恢复多行正文、中文、加号、百分号、样式和模式。测试只比对写入的元数据，页面图形未随每次输入重新排版。
- **历史文件。** 从下文 Build 5 的四份历史 PDF 批注读出 `\Pi`、`\Sigma`、`\Omega`、`\alpha`，均为 Align、36 pt、黑色。未编译文件内的源码。
- **桌面入口。** 隔离实例通过文件面板打开普通 PDF，通过专用剪贴板粘贴轮廓字体 PDF。两次均新建窗口，保留原草稿，未触发编译。用独立 AppKit 测试检查拖放回调对文件 URL、原始 PDF 数据、超限数据和多文件的处理。未验证真实跨应用拖放、TeXlet 自读、反向导入 LaTeXiT 或 PowerPoint 往返。

当前只接收单页未加密 PDF，要求存在可解析的源码。旧式 Eqnarray 映射到 Text 并包装为 `eqnarray*`。应用到编辑器的样式限于 1–512 pt 和 RGB 前景色。透明度、背景、基线与标题不应用到工作台。以上样本不代表所有重写过内容流、转码或移除元数据的文件均能恢复。

## Build 6 PDF 图形导出

参照 LaTeXiT 2.16.6 的 `MyImageView.m`（729–800）与 `LatexitEquation.m`（2774–2854）。本次只验证图形输出，TeXlet 自读、LaTeXiT 双向互读与 PowerPoint 保存重开后回读均未验证。

- 在 macOS 27.0.1 ARM64 上用本项目的 12 份 XeLaTeX 样本分别导出普通 PDF、轮廓字体 PDF 和 150% 白底轮廓字体 PDF。36 份文件均通过 qpdf 检查。pdffonts 在普通版中检测到字体，在两组轮廓版中未检测到字体。用 pdftocairo 在 432 dpi 下检查默认透明版，普通与轮廓字体两版的画布像素尺寸一致，非透明区域各边界相差至多 1 像素。
- 隔离实例通过原生保存面板和专用剪贴板导出的同一次编译结果逐字节一致。实测 ⌘S、⌘⇧C 和预览右键菜单。另用独立程序验证 AppKit 可识别 PDF 数据与文件承诺，写文件回调生成相同内容，遇到同名文件不覆盖。
- 界面自动化未产生持续按键的指针移动事件，尚未完成真实跨应用拖放验收。需分别拖至访达和 PowerPoint，并记录实际接收格式。其他平台暂时只提供保存文件。

## Build 5 字体与裁切对照

在 macOS 27.0.1 ARM64 上检查 LaTeXiT 2.16.6 源码包 `Resources/latexit-resources.graffle/image17.pdf` 至 `image20.pdf`。这四份文件由 LaTeXiT 于 2012 年生成，不能据此推断生成版本。只读检查批注中的字号与模式。另用手写的四个希腊字母命令、TeXlet 默认导言区、Align 和 36 pt 通过本机 TeX Live 2025 XeLaTeX 生成保留字体的 PDF。未将文件中的源码或导言区送入编译器。

| 样本 | 字体名称 | 历史页框（bp） | TeXlet 页框（bp） |
|---|---|---|---|
| 17 · Π | CMR10 | 26 × 25 | 25.624 × 25.365 |
| 18 · Σ | CMR10 | 22 × 25 | 23.291 × 25.494 |
| 19 · Ω | CMR10 | 24 × 27 | 23.745 × 26.272 |
| 20 · α | CMMI10 | 22 × 17 | 21.218 × 17.265 |

`pdffonts` 显示去掉子集前缀后字体名称一致，历史文件为 Type 1，TeXlet 为 Type 1C。`pdftocairo` 在 1440 dpi 下渲染透明背景，按非零透明度测量，四组笔画宽高差均不超过 1 像素（0.05 bp）。页框单边尺寸最大差约 1.29 bp，主要来自留白。暂保留现有裁切保护余量。这里只比较字形与边界，原版互读及 Office 往返均待验证。

## 载体与读写入口

| 载体 | 原版行为 | 源码定位 |
| --- | --- | --- |
| PDF 对象与批注 | 支持带转义的正文与导言区字段，以及作者为 fr.chachatelier.pierre.LaTeXiT 的批注归档。按文件实际内容识别 | LaTeXProcessor.m 290–575、LatexitEquation.m 647 起 |
| 普通 PDF | 可另用不可见文本保存元数据 | LaTeXProcessor.m 670–699 |
| 轮廓字体 PDF | 可见字形转为路径，另用不可见曲线编码数据 | LaTeXProcessor.m 629–669、2366–2477 |
| PNG / TIFF / JPEG | EXIF UserComment，载荷包括 Base64、压缩数据和 Apple 键值归档 | LatexitEquation.m 1810–1835、LaTeXProcessor.m 2841 |
| SVG | latexit 前缀的 XML 注释 | LatexitEquation.m 1840–1856、LaTeXProcessor.m 2880 |

两种 PDF 的不可见图形选项默认开启，见 PreferencesController.m 285–286。可见字形转曲和写入不可见元数据是不同操作。仅有字形路径无法还原原始 LaTeX。

### 不可见曲线

LaTeXProcessor.m 577–669 将字典序列化为二进制 plist，按 Compressor.m 的格式压缩并转成 Base64。标签中的 SHA-1 摘要作用于 Base64 文本，只用于兼容校验，不能证明来源可信。

轮廓字体 PDF 将标签的 UTF-8 字节按六个一组映射到两个控制点和一个终点，末组不足补零。整条路径缩小到百万分之一并透明描边。LatexitEquation.m 252–301、396–431 从 PDF 曲线操作数收集坐标，闭合路径时尝试将有效整数恢复成字节并校验。研究时要保留原始操作数，图形库应用矩阵后的坐标可能已经发生变化。

### TeXlet 扩展原则

Build 12 在原有 plist 字典加入可选的 `texletFormulaID` 字符串，格式为 32 位小写十六进制。导出时只有开启嵌入才写入。文件内不包含本机历史列表。缺失或格式错误时，导入为新的公式组，仍可正常恢复有效的原版字段。

以完整正文、导言区、模式、字号、前景与背景色、基线和标题为兼容核心。内部维护一份公式快照，按载体映射到原版字段。以兼容超集为目标，扩展只写入原版能容忍的位置。先验证原版能否忽略未知字段、重新导出后哪些扩展会丢失。必要时允许多个载体冗余保存同一快照。反序列化仅提取已知的数据类型，不执行载荷中的代码或程序路径。

## 回读验收矩阵

| 路径 | 要验证的结果 |
| --- | --- |
| TeXlet 导出后重新打开 | 普通 PDF、轮廓字体 PDF、PNG 的正文与导言区一致，Unicode、多行、透明背景、字号与模式均可恢复 |
| LaTeXiT → TeXlet 及反向 | 分别测试文件、剪贴板和拖放，记录原版版本与导出选项。验证源码可编辑，修改并手动编译后仍可互读 |
| P0 · Mac 上将 LaTeXiT 或 TeXlet 公式置入 PowerPoint → 保存并重开 PPTX → 取回到 TeXlet | 优先使用轮廓字体 PDF。分别验证复制和拖放能否恢复正文、导言区与样式，修改后手动编译并放回同一幻灯片 |
| P1 · Mac LaTeXiT → Mac PowerPoint → 保存 PPTX → Windows x64 PowerPoint → TeXlet | 以轮廓字体 PDF 为主。分别检查重开后的视觉效果、剪贴板格式、PPTX 内部媒体与取回的源码。补测反向路径 |
| 缺失或损坏 | 纯截图、元数据被清理、摘要错误、截断或过大载荷均不自动编译、不覆盖草稿，给出可理解的提示 |

PowerPoint 可能把 PDF 转换成 EMF，参见 [LaTeXiT-metadata-Win](https://github.com/LaTeXiT-metadata/LaTeXiT-metadata-Win)。透明路径也可能被移除或改写。测试报告须注明操作系统、Office 版本、插入方式和实际载体。直接读取 PPTX 内部资源成功不能代替从剪贴板或拖放中取回的验证。使用自制的非敏感测试材料。
