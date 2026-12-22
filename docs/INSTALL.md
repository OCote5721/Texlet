# TeXlet 开发版运行说明

当前版本用于验证桌面应用基础功能。主页可选择或拖入文件并显示路径，组件页提供交互示例，设置页可切换主题并查看版本。尚未接入公式编辑、TeX 编译或图片源码恢复。

- macOS 13 及以上使用本机生成的 TeXlet.app。开发构建使用临时签名，未经公证。
- Windows 需要 WebView2 Runtime。请优先使用 x64 版 TeXlet.exe。ARM64 构建仅供在 Parallels Desktop 虚拟机中检查 UI，处于实验阶段，不承诺稳定性。
- 本版本关闭了托盘。关闭主窗口即退出，设置保存在系统用户配置目录的 io.github.texlet 子目录下。

构建步骤见项目 README.md。当前示例功能无需安装 TeX。
