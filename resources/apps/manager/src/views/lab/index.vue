<script setup lang="ts">
/**
 * 按钮样式核对 —— 设计 QA 页(本地路由,无菜单、不进侧边栏)
 *
 * 为什么存在:本项目对 Element Plus 做了全局按钮美化(圆角/悬停浮起/阴影,见
 * src/style/beautify.scss)。美化一旦误伤「扁平语义」的变体(plain/dashed/text/link),
 * 就会出现「白底幽灵按钮悬停冒出异色光圈 + 浮起成块」这类问题,且散落在各页面不易察觉。
 * 本页把全部按钮变体集中在一个表面,改完样式逐区悬停核对即可回归。
 *
 * 用法:悬停任意按钮查看动效;每个按钮下方的 code 标签即「变体名」。
 */
import {
  Delete,
  Download,
  Edit,
  Plus,
  RefreshRight,
  Search
} from "@element-plus/icons-vue";
import { useI18n } from "vue-i18n";

defineOptions({ name: "ButtonLabPage" });

const { t } = useI18n();

/** 全类型矩阵(空串 = type 缺省的默认按钮,EP 不生成 --type 类) */
const types = ["", "primary", "success", "warning", "danger", "info"] as const;
/** 展示用标签("" → default) */
const label = (type: string) => type || "default";

/** 表格操作列演示数据 */
const sceneRows = [
  { name: "item-01", status: "Y" },
  { name: "item-02", status: "N" }
];
</script>

<template>
  <PageLayout :title="t('lab.title')" :desc="t('lab.hint')">
    <!-- 1 实体按钮 -->
    <section class="lab-sec">
      <h3>{{ t("lab.secSolid") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`solid-${type}`" class="lab-cell">
          <el-button :type="type || undefined">{{ label(type) }}</el-button>
          <code>solid {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div class="lab-cell">
          <el-button type="primary" :icon="Plus">{{
            t("common.add")
          }}</el-button>
          <code>solid primary + icon</code>
        </div>
        <div class="lab-cell">
          <el-button type="danger" :icon="Delete">{{
            t("common.delete")
          }}</el-button>
          <code>solid danger + icon</code>
        </div>
      </div>
    </section>

    <!-- 2 plain -->
    <section class="lab-sec">
      <h3>{{ t("lab.secPlain") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`plain-${type}`" class="lab-cell">
          <el-button plain :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>plain {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div class="lab-cell">
          <el-button plain type="primary" :icon="Edit">{{
            t("common.edit")
          }}</el-button>
          <code>plain primary + icon</code>
        </div>
        <div class="lab-cell">
          <el-button plain type="warning">{{ t("common.disabled") }}</el-button>
          <code>plain warning</code>
        </div>
        <div class="lab-cell">
          <el-button plain type="danger" :icon="Delete">{{
            t("common.delete")
          }}</el-button>
          <code>plain danger + icon</code>
        </div>
      </div>
    </section>

    <!-- 3 dashed -->
    <section class="lab-sec">
      <h3>{{ t("lab.secDashed") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`dashed-${type}`" class="lab-cell">
          <el-button dashed :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>dashed {{ label(type) }}</code>
        </div>
      </div>
    </section>

    <!-- 4 round / circle -->
    <section class="lab-sec">
      <h3>{{ t("lab.secRound") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`round-${type}`" class="lab-cell">
          <el-button round :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>round {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div v-for="type in types" :key="`circle-${type}`" class="lab-cell">
          <el-button circle :type="type || undefined" :icon="Search" />
          <code>circle {{ label(type) }}</code>
        </div>
      </div>
    </section>

    <!-- 5 text / link -->
    <section class="lab-sec">
      <h3>{{ t("lab.secText") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`text-${type}`" class="lab-cell">
          <el-button text :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>text {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div v-for="type in types" :key="`textbg-${type}`" class="lab-cell">
          <el-button text bg :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>text bg {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div v-for="type in types" :key="`link-${type}`" class="lab-cell">
          <el-button link :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>link {{ label(type) }}</code>
        </div>
      </div>
    </section>

    <!-- 6 size -->
    <section class="lab-sec">
      <h3>{{ t("lab.secSize") }}</h3>
      <div class="lab-row">
        <div class="lab-cell">
          <el-button size="large" type="primary">large</el-button>
          <code>large primary</code>
        </div>
        <div class="lab-cell">
          <el-button type="primary">default</el-button>
          <code>default primary</code>
        </div>
        <div class="lab-cell">
          <el-button size="small" type="primary">small</el-button>
          <code>small primary</code>
        </div>
        <div class="lab-cell">
          <el-button size="small" plain type="primary">small</el-button>
          <code>small plain primary</code>
        </div>
        <div class="lab-cell">
          <el-button size="small" plain>small</el-button>
          <code>small plain default</code>
        </div>
      </div>
    </section>

    <!-- 7 disabled / loading -->
    <section class="lab-sec">
      <h3>{{ t("lab.secState") }}</h3>
      <div class="lab-row">
        <div v-for="type in types" :key="`disabled-${type}`" class="lab-cell">
          <el-button disabled :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>disabled solid {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div
          v-for="type in types"
          :key="`disabled-plain-${type}`"
          class="lab-cell"
        >
          <el-button disabled plain :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>disabled plain {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div v-for="type in types" :key="`loading-${type}`" class="lab-cell">
          <el-button loading :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>loading solid {{ label(type) }}</code>
        </div>
      </div>
      <div class="lab-row">
        <div
          v-for="type in types"
          :key="`loading-plain-${type}`"
          class="lab-cell"
        >
          <el-button loading plain :type="type || undefined">{{
            label(type)
          }}</el-button>
          <code>loading plain {{ label(type) }}</code>
        </div>
      </div>
    </section>

    <!-- 8 icon -->
    <section class="lab-sec">
      <h3>{{ t("lab.secIcon") }}</h3>
      <div class="lab-row">
        <div class="lab-cell">
          <el-button type="primary" :icon="Plus">{{
            t("common.add")
          }}</el-button>
          <code>icon + text</code>
        </div>
        <div class="lab-cell">
          <el-button :icon="RefreshRight">{{
            t("tableBar.refresh")
          }}</el-button>
          <code>default icon + text</code>
        </div>
        <div class="lab-cell">
          <el-button type="primary" :icon="Search" />
          <code>icon only</code>
        </div>
        <div class="lab-cell">
          <el-button plain :icon="Download">{{ t("common.export") }}</el-button>
          <code>plain icon + text</code>
        </div>
      </div>
    </section>

    <!-- 9 button group -->
    <section class="lab-sec">
      <h3>{{ t("lab.secGroup") }}</h3>
      <div class="lab-row">
        <div class="lab-cell">
          <el-button-group>
            <el-button :icon="Plus" type="primary">{{
              t("common.add")
            }}</el-button>
            <el-button :icon="Edit" type="primary">{{
              t("common.edit")
            }}</el-button>
            <el-button :icon="Delete" type="primary">{{
              t("common.delete")
            }}</el-button>
          </el-button-group>
          <code>group same type</code>
        </div>
        <div class="lab-cell">
          <el-button-group>
            <el-button>{{ t("common.search") }}</el-button>
            <el-button>{{ t("common.reset") }}</el-button>
            <el-button>{{ t("common.export") }}</el-button>
          </el-button-group>
          <code>group default</code>
        </div>
        <div class="lab-cell">
          <el-button-group>
            <el-button plain type="primary">{{ t("common.edit") }}</el-button>
            <el-button plain type="danger">{{ t("common.delete") }}</el-button>
          </el-button-group>
          <code>group plain</code>
        </div>
        <div class="lab-cell">
          <el-button-group>
            <el-button plain type="primary">{{ t("common.edit") }}</el-button>
            <el-button plain type="primary">{{ t("common.search") }}</el-button>
          </el-button-group>
          <code>group plain same type</code>
        </div>
        <div class="lab-cell">
          <el-button-group>
            <el-button :icon="RefreshRight" type="primary">{{
              t("tableBar.refresh")
            }}</el-button>
          </el-button-group>
          <code>group toolbar style</code>
        </div>
      </div>
    </section>

    <!-- 10 真实场景 -->
    <section class="lab-sec">
      <h3>{{ t("lab.secScene") }}</h3>

      <h4>{{ t("lab.scnTable") }}</h4>
      <DataTable :data="sceneRows" size="small" border style="width: 720px">
        <el-table-column prop="name" :label="t('common.name')" />
        <el-table-column prop="status" :label="t('common.status')" width="90" />
        <el-table-column :label="t('common.action')" width="300">
          <template #default>
            <el-link type="primary" underline="never">{{
              t("common.edit")
            }}</el-link>
            <el-divider direction="vertical" />
            <el-button plain size="small" type="warning">{{
              t("common.disabled")
            }}</el-button>
            <el-divider direction="vertical" />
            <el-button plain size="small" type="danger">{{
              t("common.delete")
            }}</el-button>
          </template>
        </el-table-column>
      </DataTable>

      <h4>{{ t("lab.scnDialog") }}</h4>
      <div class="lab-bar">
        <el-button>{{ t("common.cancel") }}</el-button>
        <el-button type="primary">{{ t("common.confirm") }}</el-button>
        <el-button plain type="primary">{{ t("common.confirm") }}</el-button>
        <el-button size="small" plain type="primary">small</el-button>
      </div>

      <h4>{{ t("lab.scnToolbar") }}</h4>
      <div class="lab-bar">
        <el-button type="primary" :icon="Plus">{{ t("common.add") }}</el-button>
        <el-button plain :icon="Download">{{ t("common.export") }}</el-button>
        <el-button plain :icon="Search">{{ t("common.search") }}</el-button>
        <el-button plain>{{ t("common.reset") }}</el-button>
      </div>

      <h4>{{ t("lab.scnDanger") }}</h4>
      <div class="lab-bar">
        <el-button type="danger" :icon="Delete">{{
          t("common.delete")
        }}</el-button>
        <el-button plain type="danger" :icon="Delete">{{
          t("common.delete")
        }}</el-button>
        <el-button link type="danger">{{ t("common.delete") }}</el-button>
        <el-button text type="danger">{{ t("common.delete") }}</el-button>
      </div>
    </section>
  </PageLayout>
</template>

<style scoped>
.lab-sec {
  margin-bottom: 28px;
}

.lab-sec h3 {
  padding-left: 8px;
  margin: 0 0 12px;
  font-size: 14px;
  font-weight: 700;
  border-left: 3px solid var(--el-color-primary);
}

.lab-sec h4 {
  margin: 16px 0 8px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
}

.lab-row {
  display: flex;
  flex-wrap: wrap;
  gap: 14px 20px;
  align-items: flex-end;
  margin-bottom: 10px;
}

.lab-cell {
  display: flex;
  flex-direction: column;
  gap: 6px;
  align-items: flex-start;
}

.lab-cell code {
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.lab-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}
</style>
