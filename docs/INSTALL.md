# TeXlet 开发版运行说明

按 ⌘N 打开独立的空白公式窗口，⌘W 关闭当前窗口。首窗预填 `E=mc^2`，首次编译前预览为空白。双击或拖动正文上方的横线展开导言区。「设置 → 编辑」中的默认导言区保存后只用于新窗口。关闭公式窗口会丢弃其中的草稿。导出和图片回读仍待接入。

1. 请先安装 XeLaTeX、amsmath、amssymb、xcolor 和 Ghostscript。按 ⌘, 打开「编译」查看探测结果。手动选择时请保留 xelatex 的链接文件名，Ghostscript 选择 gs 或 Windows 的 gswin64c.exe。点击「自动」可清空手动路径，保存后下次编译生效。
2. **只编译可信的正文和导言区，应用尚未启用系统沙盒。** 选择 Auto 或手动选择 Display、Inline、Align、Text，点击「LaTeX」或按 ⌘Enter。编译时可点击「取消」。
3. 预览可缩放。修改正文、导言区、模式、字号或颜色后，旧图标记为过期。失败时点击「详情」查看日志，点击「定位」跳到能识别的错误行。

「设置 → 常规」调整新窗口的默认模式、字号和颜色，不改变已打开的公式。可点击色块或输入颜色值（如 `#0066DA`）后按回车。Auto 根据正文选择 Display、Align 或 Text。点击具体模式可退出 Auto。要使用 Inline，请手动选择。Auto 也会把成对环境识别为 Text，单独的 `\begin{pmatrix}…\end{pmatrix}` 需要手选 Display 或加上数学定界符。

按 ⌘⇧P 展开或收起导言区，⌘+、⌘−、⌘0 放大、缩小或复位预览。macOS 也可使用「显示」菜单。按 ⌘, 打开独立设置窗口，更改主题或导出偏好，在「关于」中核对 Build、提交号和构建时间。Windows 将 ⌘ 换成 Ctrl。关闭设置不会退出应用。

- macOS 13 及以上使用本机生成的 TeXlet.app。开发构建使用临时签名，未经公证。
- Windows 需要 WebView2 Runtime。请优先使用 x64 版 TeXlet.exe。ARM64 构建仅供在 Parallels Desktop 虚拟机中检查 UI，处于实验阶段，不承诺稳定性。
- 本版本关闭了托盘。关闭最后一个编辑窗口即退出，设置保存在系统用户配置目录的 io.github.texlet 子目录下。

构建步骤见项目 README.md。缺少工具时仍可使用编辑器。
