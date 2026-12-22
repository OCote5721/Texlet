# 组件速查

以下示例按 src/frontend/src/views 下的页面编写。运行示例的「组件」页可直接查看状态与效果。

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
- SettingNumber 使用整数，越界时恢复并通过 SettingStatus 提示。用 active 停止隐藏页面的临时编辑，resetKey 改变时可清除草稿。
- ToggleRow 使用 App.vue 提供的 fluent 状态，Windows 在 Web Components 准备完成后切换。普通文本框和 Fluent 文本框的对照见 GalleryView。
- PathLabel 的 path 属性接收完整路径。给父容器设 min-width:0，让中间折叠生效。

## 操作与反馈

- TaskCard 接收 title、detail、0 到 100 的 percent 以及 running、paused、completed、failed 之一。右侧操作通过默认插槽传入，组件不管理业务进度。
- ActionMenu 接收按钮节点 anchor 和条目 items。choose 事件返回索引，close 时卸载。放在 app-shell 下，避免祖先变换影响定位。macOS 原生上下文菜单可用 DesktopService.OpenActionMenu，返回 -1 表示取消，-2 时再用 Vue 菜单。
- WarningDialog 按需用 v-if 挂载。传入 platform、title、message、confirmLabel，处理 confirm 与 cancel。可选 alternative 第三动作。示例在 App.vue。危险动作只能在确认事件后执行。
- useCrossfade 保留离开页面至动画结束。设置 inert 防止旧面板接受输入。useSlidingIndicator 在 Windows 下移动选中指示条。
