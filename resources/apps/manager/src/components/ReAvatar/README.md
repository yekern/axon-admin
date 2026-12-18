# ReAvatar 头像组件

基于 Element Plus Avatar 组件封装的头像组件，支持通过文件ID自动获取头像URL并显示。

## 特性

- ✅ 支持通过文件ID自动获取头像URL
- ✅ 支持直接传入头像URL
- ✅ 支持圆形和方形头像
- ✅ 支持自定义大小
- ✅ 无图片时显示图标或文字
- ✅ 自动处理空值（0、null、undefined、'0'）
- ✅ 完整的 TypeScript 类型支持

## 安装

组件已内置在项目中，直接导入使用即可。

## 基础用法

### 通过ID显示头像

```vue
<template>
  <ReAvatar :id="avatarId" :size="40" />
</template>

<script setup lang="ts">
import { ref } from "vue";
import { ReAvatar } from "@/components/ReAvatar";

const avatarId = ref<number | string>(123);
</script>
```

### 直接使用URL

```vue
<template>
  <ReAvatar url="https://example.com/avatar.jpg" size="large" />
</template>

<script setup lang="ts">
import { ReAvatar } from "@/components/ReAvatar";
</script>
```

### 自定义大小

```vue
<template>
  <!-- 使用预设大小 -->
  <ReAvatar :id="avatarId" size="large" />
  <ReAvatar :id="avatarId" size="default" />
  <ReAvatar :id="avatarId" size="small" />

  <!-- 使用数字（像素） -->
  <ReAvatar :id="avatarId" :size="60" />
</template>
```

### 方形头像

```vue
<template>
  <ReAvatar :id="avatarId" shape="square" :size="40" />
</template>
```

### 无图片时显示文字

```vue
<template>
  <ReAvatar :id="avatarId" text="张三" :size="40" />
</template>
```

### 无图片时显示自定义图标

```vue
<template>
  <ReAvatar :id="avatarId" :icon="User" :size="40" />
</template>

<script setup lang="ts">
import { User } from "@element-plus/icons-vue";
import { ReAvatar } from "@/components/ReAvatar";
</script>
```

### 在用户列表中使用

```vue
<template>
  <el-table :data="userList">
    <el-table-column label="头像" width="80" align="center">
      <template #default="{ row }">
        <ReAvatar :id="row.avatar_id" :size="40" />
      </template>
    </el-table-column>
    <el-table-column prop="username" label="用户名" />
    <el-table-column prop="nickname" label="昵称" />
  </el-table>
</template>

<script setup lang="ts">
import { ReAvatar } from "@/components/ReAvatar";
</script>
```

## API

### Props

| 参数      | 说明                                               | 类型                                        | 默认值      |
| --------- | -------------------------------------------------- | ------------------------------------------- | ----------- |
| `id`      | 头像ID                                             | `number \| string \| null`                  | -           |
| `url`     | 头像URL（如果提供了URL，则直接使用，不通过ID获取） | `string`                                    | -           |
| `size`    | 头像大小                                           | `number \| 'large' \| 'default' \| 'small'` | `'default'` |
| `shape`   | 头像形状                                           | `'circle' \| 'square'`                      | `'circle'`  |
| `icon`    | 头像图标（当没有图片时显示）                       | `Component`                                 | `User`      |
| `text`    | 头像文字（当没有图片时显示，取第一个字符）         | `string`                                    | -           |
| `onError` | 头像加载失败时的回调                               | `() => void`                                | -           |
| `onLoad`  | 头像加载成功时的回调                               | `() => void`                                | -           |

### Events

组件继承 Element Plus Avatar 组件的所有事件。

## 后端接口要求

组件使用接口 `/attachment/url` 来获取头像URL，后端需要返回以下格式：

### 请求格式

- **URL**: `GET /attachment/url?id={文件ID}`
- **参数**:
  - `id`: 文件ID

### 响应格式

```json
{
  "success": true,
  "data": {
    "id": 123,
    "url": "https://example.com/avatar.jpg"
  }
}
```

### 错误响应

```json
{
  "success": false,
  "message": "获取失败的原因"
}
```

## 空值处理

组件会自动将以下值视为空值，不会发起请求：

- `null`
- `undefined`
- `''`（空字符串）
- `0`（数字）
- `'0'`（字符串）

当值为空时，组件会显示默认图标或文字。

## 使用场景

1. **用户头像**：在用户列表、用户详情等页面显示头像
2. **评论头像**：在评论列表显示用户头像
3. **导航栏头像**：在顶部导航栏显示当前用户头像
4. **消息列表**：在消息列表中显示发送者头像

## 注意事项

1. **ID优先级**：如果同时提供了 `id` 和 `url`，`url` 优先级更高，会直接使用URL而不通过ID获取。

2. **空值处理**：当ID为 `0` 或 `'0'` 时，组件会视为空值，不会发起请求，会显示默认图标或文字。

3. **文字显示**：当提供 `text` 属性时，组件会显示文字的第一个字符（大写）。

4. **图标显示**：当没有图片且没有文字时，组件会显示默认的 `User` 图标，也可以通过 `icon` 属性自定义图标。

5. **大小设置**：
   - 使用预设值：`'large'`（40px）、`'default'`（40px）、`'small'`（24px）
   - 使用数字：直接指定像素值，如 `:size="60"`

## 示例

### 完整示例：用户列表

```vue
<template>
  <el-table :data="userList" border>
    <el-table-column label="头像" width="80" align="center">
      <template #default="{ row }">
        <ReAvatar :id="row.avatar_id" :size="40" />
      </template>
    </el-table-column>
    <el-table-column prop="username" label="用户名" />
    <el-table-column prop="nickname" label="昵称" />
    <el-table-column prop="email" label="邮箱" />
  </el-table>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { ReAvatar } from "@/components/ReAvatar";
import { getUserList } from "@/api/user";

const userList = ref([]);

onMounted(async () => {
  const res = await getUserList();
  if (res.success) {
    userList.value = res.data;
  }
});
</script>
```

### 示例：导航栏头像

```vue
<template>
  <el-dropdown>
    <span class="user-info">
      <ReAvatar :id="userInfo.avatar_id" :size="32" />
      <span>{{ userInfo.nickname }}</span>
    </span>
    <template #dropdown>
      <el-dropdown-menu>
        <el-dropdown-item>个人中心</el-dropdown-item>
        <el-dropdown-item>退出登录</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>

<script setup lang="ts">
import { ReAvatar } from "@/components/ReAvatar";
</script>
```

### 示例：评论列表

```vue
<template>
  <div class="comment-list">
    <div v-for="comment in comments" :key="comment.id" class="comment-item">
      <ReAvatar :id="comment.user.avatar_id" :size="36" />
      <div class="comment-content">
        <div class="comment-author">{{ comment.user.nickname }}</div>
        <div class="comment-text">{{ comment.content }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ReAvatar } from "@/components/ReAvatar";
</script>

<style scoped>
.comment-item {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.comment-content {
  flex: 1;
}

.comment-author {
  font-weight: bold;
  margin-bottom: 4px;
}
</style>
```

## 更新日志

### v1.0.0

- 初始版本
- 支持通过ID获取头像URL
- 支持直接使用URL
- 支持圆形和方形头像
- 支持自定义大小
- 支持文字和图标显示
- 自动处理空值
