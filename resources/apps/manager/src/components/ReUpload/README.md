# ReUpload 上传组件

基于 Element Plus Upload 组件封装的上传组件，支持图片和文件上传，自动返回文件ID。

## 特性

- ✅ 支持图片和文件两种类型（通过 `type` prop 控制）
- ✅ 支持单选和多选模式
- ✅ 自动返回文件ID（通过 `v-model` 绑定）
- ✅ 支持拖拽上传
- ✅ 支持文件大小和类型校验
- ✅ 支持自定义上传接口
- ✅ 支持按业务模块目录存储（`module` prop，如 `user/avatar`，后端按 模块/年月日/文件名 落位）
- ✅ 图片预览：单图头像式预览、多图相册内置大图查看器
- ✅ 完整的 TypeScript 类型支持

## 安装

组件已内置在项目中，直接导入使用即可。

## 基础用法

### 单图片上传

```vue
<template>
  <ReUpload v-model="imageId" type="image" :limit="1" />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReUpload } from "@/components/ReUpload";

const imageId = ref<number | string>();
</script>
```

### 多图片上传

```vue
<template>
  <ReUpload
    v-model="imageIds"
    type="image"
    :multiple="true"
    :limit="5"
    :max-size="5"
  />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReUpload } from "@/components/ReUpload";

const imageIds = ref<Array<number | string>>([]);
</script>
```

### 文件上传

```vue
<template>
  <ReUpload
    v-model="fileId"
    type="file"
    :max-size="10"
    tip="支持上传PDF、Word、Excel等文件，最大10MB"
  />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReUpload } from "@/components/ReUpload";

const fileId = ref<number | string>();
</script>
```

### 拖拽上传

```vue
<template>
  <ReUpload v-model="imageId" type="image" :drag="true" />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReUpload } from "@/components/ReUpload";

const imageId = ref<number | string>();
</script>
```

### 在表单中使用

```vue
<template>
  <el-form :model="form" label-width="100px">
    <el-form-item label="分类图标">
      <ReUpload v-model="form.icon_id" type="image" :limit="1" :max-size="2" />
    </el-form-item>

    <el-form-item label="附件">
      <ReUpload
        v-model="form.attachment_ids"
        type="file"
        :multiple="true"
        :limit="5"
      />
    </el-form-item>

    <el-form-item>
      <el-button type="primary" @click="handleSubmit">提交</el-button>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReUpload } from "@/components/ReUpload";

const form = ref({
  icon_id: undefined as number | string | undefined,
  attachment_ids: [] as Array<number | string>
});

const handleSubmit = () => {
  // form.value.icon_id 就是图片ID
  // form.value.attachment_ids 就是附件ID数组
  console.log("提交数据:", form.value);
};
</script>
```

## API

### Props

| 参数           | 说明                                                                           | 类型                                          | 默认值                                    |
| -------------- | ------------------------------------------------------------------------------ | --------------------------------------------- | ----------------------------------------- |
| `modelValue`   | v-model 绑定的文件ID（单个）或文件ID数组（多个）                               | `number \| string \| Array<number \| string>` | -                                         |
| `type`         | 上传类型：'image' 图片 \| 'file' 文件                                          | `'image' \| 'file'`                           | `'file'`                                  |
| `multiple`     | 是否支持多选                                                                   | `boolean`                                     | `false`                                   |
| `limit`        | 最大上传数量                                                                   | `number`                                      | `1`                                       |
| `maxSize`      | 文件大小限制（单位：MB）                                                       | `number`                                      | `10`                                      |
| `showFileList` | 是否显示文件列表                                                               | `boolean`                                     | `true`                                    |
| `listType`     | 文件列表类型：'text' 文本列表 \| 'picture' 图片列表 \| 'picture-card' 图片卡片 | `'text' \| 'picture' \| 'picture-card'`       | `'text'`（图片类型默认 `'picture-card'`） |
| `disabled`     | 是否禁用                                                                       | `boolean`                                     | `false`                                   |
| `autoUpload`   | 是否自动上传                                                                   | `boolean`                                     | `true`                                    |
| `drag`         | 是否支持拖拽上传                                                               | `boolean`                                     | `false`                                   |
| `accept`       | 接受的文件类型（如：'.pdf,.doc,.docx'）                                        | `string`                                      | `''`（图片类型默认 `'image/*'`）          |
| `tip`          | 提示文字                                                                       | `string`                                      | `''`                                      |
| `action`       | 上传接口地址（可选，默认使用公共上传接口）                                     | `string`                                      | `''`                                      |
| `module`       | 业务模块目录（如 `user/avatar`），后端按 模块/年月日/文件名 存储；空走默认目录 | `string`                                      | `''`                                      |

### Events

| 事件名              | 说明               | 回调参数                                                            |
| ------------------- | ------------------ | ------------------------------------------------------------------- |
| `update:modelValue` | v-model 更新事件   | `(value: number \| string \| Array<number \| string> \| undefined)` |
| `change`            | 文件ID变化时触发   | `(value: number \| string \| Array<number \| string> \| undefined)` |
| `success`           | 文件上传成功时触发 | `(file: UploadFile, response: any)`                                 |
| `error`             | 文件上传失败时触发 | `(error: Error, file: UploadFile)`                                  |
| `remove`            | 文件移除时触发     | `(file: UploadFile)`                                                |

## 后端接口要求

组件使用公共上传接口 `/attachment/upload`，后端需要返回以下格式：

### 请求格式

- **URL**: `POST /attachment/upload`（需登录态，JWT 鉴权）
- **Content-Type**: `multipart/form-data`
- **参数**:
  - `file`: 文件对象
  - `type`: 上传类型（'image' 或 'file'，仅前端校验语义，后端存储不据此分目录）
  - `module`: 业务模块（可选，如 `user/avatar`；只允许小写字母/数字/中划线/下划线多级，如 `user/avatar`；空走默认目录）
- **存储规则**: 传了 `module` 按 `module/年月日/文件名` 存储；未传按 `年月日/文件名`（默认目录）。相同内容的文件仅在同一 `module` 内去重。

### 响应格式

```json
{
  "success": true,
  "data": {
    "id": 123, // 文件ID（必填）
    "url": "https://example.com/file.jpg" // 文件URL（必填）
  }
}
```

### 错误响应

```json
{
  "success": false,
  "message": "上传失败的原因"
}
```

## 默认行为

1. **图片类型** (`type="image"`):
   - 默认 `accept="image/*"`
   - 默认 `listType="picture-card"`（图片卡片样式）
   - 自动校验文件类型必须是图片

2. **文件类型** (`type="file"`):
   - 默认 `accept=""`（接受所有文件）
   - 默认 `listType="text"`（文本列表样式）

3. **单选模式** (`multiple=false`):
   - `v-model` 绑定单个文件ID
   - 上传新文件会自动替换旧文件

4. **多选模式** (`multiple=true`):
   - `v-model` 绑定文件ID数组
   - 可以上传多个文件

## 注意事项

1. **文件ID类型**: 组件支持 `number` 和 `string` 类型的文件ID，根据后端返回的类型自动处理。

2. **初始化数据**: 如果表单编辑时需要回显已上传的文件，直接将文件ID赋值给 `v-model` 即可。组件会自动处理文件列表显示（注意：如果后端提供了根据ID获取文件信息的接口，可以在组件中优化回显逻辑）。

3. **文件大小限制**: 默认最大 10MB，可以通过 `maxSize` prop 自定义。

4. **文件类型限制**:
   - 图片类型会自动校验文件必须是图片格式
   - 文件类型可以通过 `accept` prop 自定义（如：`.pdf,.doc,.docx`）

5. **提交表单**: 提交表单时，`v-model` 绑定的值就是文件ID（或ID数组），可以直接提交到后端，无需额外处理。

## 示例

### 完整示例：分类管理表单

```vue
<template>
  <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
    <el-form-item label="分类名称" prop="title">
      <el-input v-model="form.title" placeholder="请输入分类名称" />
    </el-form-item>

    <el-form-item label="分类图标" prop="icon_id">
      <ReUpload
        v-model="form.icon_id"
        type="image"
        :limit="1"
        :max-size="2"
        tip="建议上传 48x48 像素的图标，支持 JPG、PNG 格式，最大 2MB"
      />
    </el-form-item>

    <el-form-item label="分类描述" prop="description">
      <el-input
        v-model="form.description"
        type="textarea"
        :rows="3"
        placeholder="请输入分类描述"
      />
    </el-form-item>

    <el-form-item>
      <el-button type="primary" @click="handleSubmit">提交</el-button>
      <el-button @click="handleReset">重置</el-button>
    </el-form-item>
  </el-form>
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ElMessage } from "element-plus";
import { ReUpload } from "@/components/ReUpload";
import type { FormInstance } from "element-plus";

const formRef = ref<FormInstance>();

const form = ref({
  title: "",
  icon_id: undefined as number | string | undefined,
  description: ""
});

const rules = {
  title: [{ required: true, message: "请输入分类名称", trigger: "blur" }]
};

const handleSubmit = async () => {
  if (!formRef.value) return;

  await formRef.value.validate(valid => {
    if (valid) {
      // form.value.icon_id 就是图片ID，可以直接提交
      console.log("提交数据:", form.value);
      ElMessage.success("提交成功");
    }
  });
};

const handleReset = () => {
  formRef.value?.resetFields();
};
</script>
```

## 更新日志

### v1.1.0

- 新增 `module` prop：按业务模块目录存储（透传上传接口）
- 修复复用同一组件切换编辑对象时回显旧图的问题（modelValue 集合变化才重拉，失败单条跳过）
- 图片点击预览改为内置大图查看器（多图可左右切换），不再新开窗口
- 头像预览删除按钮改为整层遮罩悬停显示（Element Plus Avatar 风格）

### v1.0.0

- 初始版本
- 支持图片和文件上传
- 支持单选和多选模式
- 自动返回文件ID
