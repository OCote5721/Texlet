# 本地 DEV 交付

普通编译、调试、打包都在根目录 `tmp/` 完成。需要交给用户试用时才更换 `release/`。三个目录都由工具按需创建，未随源码 ZIP 分发。Git 只保留源码、必要资源和说明，成品需要另行备份。

| 目录 | 内容 |
| --- | --- |
| `tmp/bin/` | 可重新生成的产物与打包记录 |
| `release/` | 当前 Build 的 macOS 应用、平台 ZIP 及 BUILD_INFO.md |
| `archive/0.1.0-build3/` | 历史 ZIP 和 BUILD_INFO.md，按实际版本和编号命名 |

## 建议顺序

1. 在 [app.json](../src/app.json) 手动维护版本。独立验收的新功能或重要修复递增一次 Build。两端、补包及微调复打共用同一编号，升级版本时继续计数。
2. 在 src 运行以下命令。检查实际界面和业务行为。使用 Git 时，验证后先提交相关源码，再打包交付。

```sh
wails3 build
go test ./...
go vet ./...
npm --prefix frontend test
node --test build/compact.test.mjs
# 在这里完成实测和本地提交
wails3 package
node build/promote.mjs
```

3. 打开 `release/TeXlet.app` 或对应平台的解压包，在「设置 → 关于」核对品牌、版本、渠道与 Build。核对 BUILD_INFO.md 的平台、Git 短提交号、UTC 时间、SHA-256、上一批链接。可通过 `--checks "已通过 Go 测试，未做桌面验收。"` 添加真实的验证结果，也可事后补充记录。

macOS ARM64 为优先验收平台。Mac 上交叉编译的 Windows EXE 只用于构建验证，Windows ZIP 需在 Windows 上打包和校验。ARM64 仅按需用于 Parallels Desktop 的实验性 UI 检查。

## 交付边界

- [stamp.mjs](../src/build/stamp.mjs) 只为 DEV 写入构建信息。源码目录有未提交改动会显示 `-dirty`，可以调试，交付前需提交并重打。没有可用 Git 版本时只显示时间。BETA 与 RELEASE 沿用平台打包流程，另行处理发布。
- [promote.mjs](../src/build/promote.mjs) 仅在本地工作。macOS 检查包身份、架构、签名与二进制摘要后创建并测试 ZIP。Windows 使用系统 tar 检查标准 ZIP 中的 EXE、安装说明和许可。每次打完一个架构随即交付，再打下一个架构。脚本不执行 UI 测试，不上传文件。
- 新 Build 先在 tmp 准备并验证，再将整批旧交付移至 archive，修正记录中的链接，最后换入新交付。若换入失败则尝试恢复旧目录。旧记录无法识别、Build 倒退或归档冲突时停止。保留 BUILD_INFO.md 首行和各平台二级标题。
- 从 Build 9 起，macOS 交付成功后逐批核对归档 ZIP 摘要、完整性与应用内所有文件的字节。确认一致才移除重复的 .app。校验失败时保留原件。仍在运行的应用临时移至 tmp/retired/，下次交付时重新核对。当前 release/ 仍保留可运行的应用。
- 同 Build 补平台包沿用普通命令。同目标复打用 `node build/promote.mjs --replace`，仅替换对应平台产物和记录，保留同批其他文件，不另建归档。
- 切换目录时暂停外部同步。异常中断后先核对 release、archive 和 tmp/promote-*，确认没有运行中的交付任务后才能移除残留的 tmp/promote.lock 目录。
