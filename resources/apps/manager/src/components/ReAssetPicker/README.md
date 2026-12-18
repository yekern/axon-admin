# ReAssetPicker 素材选择组件

弹窗式素材选择器：点击触发按钮弹出模态框，支持**新上传素材**(拖拽/点击)与**从素材库挑选已上传素材**(图片/视频/文档网格)，确定后回填附件 ID。适合 banner 图、内容配图、视频、合同附件等「先上传后引用」的场景。

## 特性

- ✅ 触发区形态随 `type` 自适应:**图片**=占位预览/照片墙(单选选完图覆盖占位,多选磁贴排列,
  悬停可查看大图/移除,尺寸 `width`/`height` 可调);**视频**=磁贴卡;文件/全类型=按钮+已选列表
- ✅ 弹窗内拖拽/点击上传，上传成功自动加入已选列表并同步进素材库
- ✅ 素材库网格展示：图片缩略/视频首帧/文档图标，按 `attachment` 附件数据源分页
- ✅ **素材卡交互**：点击卡片=选择(勾选角标),卡片底部操作条**预览/复制链接/删除**
  与点选互不冲突(预览按类型打开大图/播放/新窗口;复制=复制访问链接;删除需确认,
  成功后同步清理已选列表与引用)
- ✅ 类型限定与切换：图片/视频/文档/全部（`type` prop 固定或弹窗内 tabs 切换）
- ✅ 单选互斥/多选编号角标、数量上限、已选汇总条实时移除
- ✅ 图片悬停放大查看、视频悬停播放、文档悬停打开
- ✅ 已选素材在触发区展示(缩略/图标)，可单独移除
- ✅ 新上传素材可指定业务模块（`module`，按 `module/年月日/文件名` 落库）
- ✅ `v-model` 绑定附件 ID（与 `ReUpload` 同体系，业务直接存 ID，展示用后端 url 接口）

## 基础用法

### 单选图片（从素材库挑图或上传新图）

```vue
<template>
  <ReAssetPicker
    v-model="coverId"
    type="image"
    module="banner"
    :max-size="10"
  />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReAssetPicker } from "@/components/ReAssetPicker";

const coverId = ref<string>();
</script>
```

### 多选（图片/视频/文档混合，可切换类型）

```vue
<template>
  <ReAssetPicker
    v-model="assetIds"
    type=""
    multiple
    :limit="6"
    title="选择素材"
  />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReAssetPicker } from "@/components/ReAssetPicker";

const assetIds = ref<string[]>([]);
</script>
```

### 自定义触发区(#trigger 插槽)

```vue
<ReAssetPicker v-model="logoId" type="image">
  <template #trigger="{ open }">
    <el-button @click="open">换一张 Logo</el-button>
  </template>
</ReAssetPicker>
```

## API

### Props

| 参数             | 说明                                                                                                                                                                        | 类型                                 | 默认值      |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ | ----------- |
| `modelValue`     | v-model 附件 ID——**单选(string,multiple=false 默认)回 `string\|undefined`,多选回 `string[]`**,由 multiple 参数决定返回形态;单选模式下外部误传数组会自动只保留首条并回写单值 | `string \| string[]`                 | -           |
| `type`           | 素材类型限定：`image` 图片 / `video` 视频 / `file` 文档 / `''` 全部（弹窗内 tabs 切换）                                                                                     | `'' \| 'image' \| 'video' \| 'file'` | `''`        |
| `multiple`       | 是否多选                                                                                                                                                                    | `boolean`                            | `false`     |
| `limit`          | 最大可选数量                                                                                                                                                                | `number`                             | `1`         |
| `module`         | 新上传素材的业务模块（如 `user/avatar`；空走后端默认目录）                                                                                                                  | `string`                             | `''`        |
| `maxSize`        | 新上传文件大小限制（MB）                                                                                                                                                    | `number`                             | `20`        |
| `accept`         | 上传 accept（仅 `type="file"` 时生效，默认不过滤）                                                                                                                          | `string`                             | `''`        |
| `title`          | 弹窗标题                                                                                                                                                                    | `string`                             | `选择素材`  |
| `buttonText`     | 触发按钮/占位卡文案                                                                                                                                                         | `string`                             | `选择素材`  |
| `width`/`height` | 触发区媒体墙磁贴宽高(px,`type=image/video` 生效)                                                                                                                            | `number`                             | `148`/`148` |
| `disabled`       | 是否禁用                                                                                                                                                                    | `boolean`                            | `false`     |

### Events

| 事件名              | 说明                | 回调参数                          |
| ------------------- | ------------------- | --------------------------------- |
| `update:modelValue` | v-model 更新        | `string \| string[] \| undefined` |
| `change`            | 确定/移除后 ID 变化 | 同上                              |
| `success`           | 上传成功            | `{ id, url }`                     |
| `error`             | 上传失败            | `Error`                           |

### Slots

| 插槽名    | 说明                                        | 作用域             |
| --------- | ------------------------------------------- | ------------------ |
| `trigger` | 自定义触发区（不传则显示默认按钮+已选预览） | `{ open, picked }` |

## 素材库数据说明

- 列表/类型筛选/分页复用 `GET /admin/api/attachment/page`，`media_type` 参数按扩展名归类（集合与后端一致：图片 `.jpg,.jpeg,.png,.gif,.webp,.svg,.bmp,.ico`，视频 `.mp4,.mov,.avi,.mkv,.webm,.flv,.m4v`，文档为其余类型）
- 上传走 `POST /admin/api/attachment/upload`（需登录），上传内容会按渠道白名单校验（`allowed_types` 需包含目标类型，如上传视频需渠道配置允许 `.mp4`）
- 已选素材回填的是**附件 ID**；展示 URL 请用后端 `attachment/url?id=` 接口（组件触发区预览已自动处理）

## 注意事项

1. **文件类型限制**：除了前端 `accept`/`type` 校验，后端存储渠道 `allowed_types` 白名单也会拦截（渠道留空则继承 config 段）；视频上传前请确认渠道已放行视频扩展名。
2. **多选上限**：`limit` 只约束“已选数量”，不影响继续上传新素材入库（超出上限时提示但不上选）。
3. **组件间关系**：`ReUpload` 面向“本表单上传并立即展示”；`ReAssetPicker` 面向“素材库 + 新上传”的选择器场景，两者 v-model 都是附件 ID，可互换。
