# 组件速查

以下示例按 src/frontend/src/views 下的页面编写。设置控件的实际用法见 SettingsView.vue。

## 公式编辑

- TextPane.vue 接收 v-model 字符串、settings、label、autofocus 和 syntax 属性。texEditor.ts 配置 CodeMirror 6 的语法、历史和快捷键。切换数学模式只替换语言配置，不重建编辑状态。
- texLanguage.ts 定义文本、行内数学和块级数学的 StreamLanguage 分词器。texCommands.ts 为补全和高亮提供相同的运算符、符号与环境名称。texLanguage.test.mjs 检查高亮输出和模式切换。
- editorColors.ts 按应用、系统和编辑器外观选择有效配色。TextPane.vue 通过局部 CSS 变量分别控制编辑区和语法配色，主题更改不会替换文档。
- completions.ts 使用 CodeMirror 的补全源，并用 StateField 保存嵌套命令的参数范围。用户完成内层参数后回到外层，TextPane.vue 通过 Compartment 切换自动提示。只从当前导言区读取常见单行 `\newcommand`、`\renewcommand`、`\providecommand` 和 `\DeclareMathOperator` 声明，按必选参数数目补齐花括号。不展开宏，不运行 TeX。
- SourceEditor.vue 使用 v-show 折叠导言区。正文和导言区独立维护光标、滚动和撤销历史。
- WorkspaceView.vue 通过 useFormula.ts 从 settings 一次性复制新窗口的公式默认值，显示和编辑偏好持续同步。ModeSelector.vue 用 v-model 保存选择，applied 显示实际模式。sample 控制首窗源码预填。useCompilation.ts 提交快照、取消任务和标识过期预览。FormulaPreview.vue 显示结果和可展开的错误日志，SourceEditor.locate 按区域定位行号。PreviewZoom.vue 提供垂直滑块与步进按钮。缩放与导言区菜单命令只发送到当前编辑窗口。useImports 保存窗口内的导入与撤销记录，恢复时一并切换两块编辑器的 CodeMirror 状态。
- HistoryView.vue 独立显示分组和版本，搜索和分页由 Go 处理。打开后刷新，关闭时释放当前页。通过 InitialDraft 一次性把恢复版本或独立副本传给新窗口，useFormula 优先使用这份草稿。useImports 保存和恢复公式 ID。
- SettingsView.vue 管理分类，macOS 下通过 SettingsLayout 同步原生工具栏选择和页面高度。PreambleSettings.vue 负责模板草稿、默认选择和保存。SourceEditor.vue 的导言区菜单使用 preambles.ts 匹配模板，通过 TextPane.replaceSource 切换。
- CompilerSettings.vue 用同一个输入框显示自动探测结果和手动路径，通过校验后自动保存，下次编译生效。

## 输入与选择

```vue
<script setup lang="ts">
import { ref } from 'vue'
import SelectMenu from '../components/SelectMenu.vue'
import SettingNumber from '../components/SettingNumber.vue'
import ToggleRow from '../components/ToggleRow.vue'

defineProps<{ fluent: boolean }>()
const mode = ref('auto')
const variants = [{ value: 'auto', label: '自动' }, { value: 'manual', label: '手动' }]
const enabled = ref(true)
const count = ref(3)
</script>

<template>
  <div class="settings-page">
    <div class="settings-scroll">
      <div class="settings-group">
        <div class="setting-row">
          <span>模式</span>
          <SelectMenu v-model="mode" :options="variants" aria-label="模式"/>
        </div>
        <ToggleRow v-model="enabled" label="启用" :fluent="fluent"/>
        <SettingNumber v-model="count" label="数量" :min="1" :max="99" :disabled="!enabled"/>
      </div>
    </div>
  </div>
</template>
```

- SelectMenu 支持字符串、数值和布尔值。键盘移动只预览，确认时提交。表单可监听 change。
- SettingNumber 的 stepSize 默认为 1，公式字号使用 0.5。越界时恢复并通过 SettingStatus 提示。用 active 停止隐藏页面的临时编辑，resetKey 改变时可清除草稿。
- ToggleRow 使用 App.vue 提供的 fluent 状态，Windows 在 Web Components 准备完成后切换。未加载 Fluent 时使用系统控件。
- PathLabel 的 path 属性接收完整路径。给父容器设 min-width:0，让中间折叠生效。

## 操作与反馈

- TaskCard 接收 title、detail、0 到 100 的 percent 以及 running、paused、completed、failed 之一。右侧操作通过默认插槽传入，组件不管理业务进度。
- ActionMenu 接收按钮节点 anchor 和条目 items。choose 事件返回索引，close 时卸载。放在 app-shell 下，避免祖先变换影响定位。macOS 原生上下文菜单可用 DesktopService.OpenActionMenu，返回 -1 表示取消，-2 时再用 Vue 菜单。
- WarningDialog 按需用 v-if 挂载。传入 platform、title、message、confirmLabel，处理 confirm 与 cancel。可选 alternative 第三动作。示例在 App.vue。危险动作只能在确认事件后执行。
- useCrossfade 保留离开页面至动画结束。设置 inert 防止旧面板接受输入。useSlidingIndicator 在 Windows 下移动选中指示条。
