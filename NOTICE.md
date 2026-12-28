# 代码来源与许可

本模板自 [DownKyi Next](https://github.com/OCote5721/DownkyiNext) 的 v0.1.0-beta-build50（6946a53b59538df6bd100d57697b9723d8e4fe81）提取并修改。保留原项目的 [GNU GPL v3 许可全文](LICENSE)。原项目注明其基于 [leiurayer/DownKyi](https://github.com/leiurayer/downkyi) 重构。

本次修改包括拆分桌面服务、去除下载与账号业务、替换示例资源、增加独立设置、页面示例和动态构建元数据。来源信息保留在本文件，不作为应用品牌显示。

CodeMirror 6、Lezer 及相关依赖的 MIT 许可和版权声明见 [editor-licenses.txt](src/frontend/public/editor-licenses.txt)，随前端静态资源一同嵌入应用。

编辑器内置 [JetBrains Mono v2.304](https://github.com/JetBrains/JetBrainsMono/releases/tag/v2.304) 的 JetBrainsMonoNL-Regular.ttf，未修改字体。版权与 SIL Open Font License 1.1 全文见 [JetBrainsMono-OFL.txt](src/frontend/public/fonts/JetBrainsMono-OFL.txt)，随字体一起嵌入应用。上游发布压缩包 SHA-256 为 `6f6376c6ed2960ea8a963cd7387ec9d76e3f629125bc33d1fdcd7eb7012f7bbf`。

独立编译核心使用 [pdfcpu](https://github.com/pdfcpu/pdfcpu/tree/v0.16.4) v0.16.4（Apache License 2.0）。Ghostscript 和 XeLaTeX 由本机提供，当前开发包未随附这些程序。

写入公式元数据时使用 [howett.net/plist](https://github.com/DHowett/go-plist/tree/ee69052608d9) 的二进制 plist 编码器。版本锁定于 src/go.mod，版权及许可见 [plist-license.txt](src/frontend/public/plist-license.txt)，随前端资源嵌入应用。

历史预览缩略图使用 golang.org/x/image/draw v0.47.0。版权及许可见 [x-image-license.txt](src/frontend/public/x-image-license.txt)，随前端资源嵌入应用。

MathML 转换使用 [KaTeX](https://github.com/KaTeX/KaTeX) v0.19.4，MIT 许可和版权声明见 [katex-license.txt](src/frontend/public/katex-license.txt)，随前端静态资源嵌入应用。SVG 转换调用本机 Poppler 的 pdftocairo，开发包未随附该程序。

第三方组件采用各自许可。Go 与前端的依赖清单见 src/go.mod 和 src/frontend/package-lock.json。对外分发前，请复核所用组件的许可、声明和对应源码提供方式。
