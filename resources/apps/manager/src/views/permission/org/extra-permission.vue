<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { useI18n } from "vue-i18n";
import { getMenuList } from "@/api/menu";
import {
  getUserExtraPermissions,
  grantUserExtraPermission,
  revokeUserExtraPermission,
  type ExtraPermissionItem
} from "@/api/user";
import { formatDateTime } from "@/utils/formatTime";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({ name: "UserExtraPermission" });

const props = defineProps<{
  user: { id: string; username: string; nickname?: string };
}>();
const emit = defineEmits<{ changed: [] }>();

const { t, locale } = useI18n();

type MenuNode = {
  id: string;
  pid: string;
  title: string;
  title_i18n?: Record<string, string>;
  type: number;
  status?: string;
  permission?: string;
  children?: MenuNode[];
  displayTitle?: string;
  disabled?: boolean;
  roleGranted?: boolean;
  extraGranted?: boolean;
};

const loading = ref(false);
const saving = ref(false);
const menuTree = ref<MenuNode[]>([]);
const roleMenuIDs = ref<string[]>([]);
const grants = ref<ExtraPermissionItem[]>([]);
const treeRef = ref<any>(null);
const expiryMode = ref("1h");
const customExpiry = ref("");
const reason = ref("");

const EXPIRY_OPTIONS = [
  { value: "10m", key: "permission.userExtra10m" },
  { value: "1h", key: "permission.userExtra1h" },
  { value: "8h", key: "permission.userExtra8h" },
  { value: "1d", key: "permission.userExtra1d" },
  { value: "7d", key: "permission.userExtra7d" },
  { value: "30d", key: "permission.userExtra30d" },
  { value: "permanent", key: "permission.userExtraPermanent" },
  { value: "custom", key: "permission.userExtraCustom" }
] as const;

const PRESET_SECONDS: Record<string, number> = {
  "10m": 10 * 60,
  "1h": 3600,
  "8h": 8 * 3600,
  "1d": 24 * 3600,
  "7d": 7 * 24 * 3600,
  "30d": 30 * 24 * 3600
};

const roleSet = computed(() => new Set(roleMenuIDs.value));
const grantMap = computed(
  () => new Map(grants.value.map(item => [item.menu_id, item]))
);

const buttonIDs = computed(() => {
  const set = new Set<string>();
  const walk = (nodes: MenuNode[]) => {
    for (const node of nodes) {
      if (Number(node.type) === 2) set.add(node.id);
      if (node.children?.length) walk(node.children);
    }
  };
  walk(menuTree.value);
  return set;
});

const checkedKeys = computed(() => {
  const keys: string[] = [];
  for (const id of roleSet.value) {
    if (buttonIDs.value.has(id)) keys.push(id);
  }
  for (const id of grantMap.value.keys()) {
    if (buttonIDs.value.has(id)) keys.push(id);
  }
  return keys;
});

const treeData = computed(() => decorate(menuTree.value));

function titleOf(node: MenuNode): string {
  return node.title_i18n?.[locale.value] || node.title || node.id;
}

function decorate(nodes: MenuNode[]): MenuNode[] {
  return nodes.map(node => {
    const isButton = Number(node.type) === 2;
    const roleGranted = roleSet.value.has(node.id);
    const extraGranted = grantMap.value.has(node.id);
    return {
      ...node,
      displayTitle: titleOf(node),
      roleGranted,
      extraGranted,
      disabled: !isButton || roleGranted || extraGranted || node.status === "N",
      children: node.children?.length ? decorate(node.children) : undefined
    };
  });
}

function syncChecked() {
  treeRef.value?.setCheckedKeys(checkedKeys.value);
}

function newCheckedKeys(): string[] {
  const checked = (treeRef.value?.getCheckedKeys() as string[]) || [];
  return checked.filter(
    id => !roleSet.value.has(id) && !grantMap.value.has(id)
  );
}

function expiryAtValue(): number {
  if (expiryMode.value === "permanent") return 0;
  if (expiryMode.value === "custom") {
    const ms = Number(customExpiry.value);
    return Number.isFinite(ms) && ms > 0 ? Math.floor(ms / 1000) : 0;
  }
  return (
    Math.floor(Date.now() / 1000) + (PRESET_SECONDS[expiryMode.value] || 3600)
  );
}

function remainingText(expiresAt: number): string {
  if (!expiresAt) return t("permission.userExtraPermanent");
  const secs = expiresAt - Math.floor(Date.now() / 1000);
  if (secs <= 0) return t("permission.userExtraExpired");
  const days = Math.floor(secs / 86400);
  const hours = Math.floor((secs % 86400) / 3600);
  const minutes = Math.floor((secs % 3600) / 60);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${minutes}m`;
  return `${minutes}m`;
}

async function load() {
  loading.value = true;
  try {
    const [menuRes, permissionRes] = await Promise.all([
      getMenuList(),
      getUserExtraPermissions(props.user.id)
    ]);
    if (isOk(menuRes)) {
      menuTree.value = menuRes.data || [];
    } else {
      ElMessage.error(errText(menuRes, t("permission.userExtraLoadFail")));
    }
    if (isOk(permissionRes)) {
      roleMenuIDs.value = permissionRes.data?.role_menu_ids || [];
      grants.value = permissionRes.data?.extra || [];
    } else {
      ElMessage.error(
        errText(permissionRes, t("permission.userExtraLoadFail"))
      );
    }
    await nextTick();
    syncChecked();
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userExtraLoadFail")));
  } finally {
    loading.value = false;
  }
}

async function handleGrant() {
  const menuIDs = newCheckedKeys();
  if (!menuIDs.length) {
    ElMessage.warning(t("permission.userExtraSelectRequired"));
    return;
  }
  if (!reason.value.trim()) {
    ElMessage.warning(t("permission.userExtraReasonRequired"));
    return;
  }
  const expiresAt = expiryAtValue();
  if (expiryMode.value === "custom" && !expiresAt) {
    ElMessage.warning(t("permission.userExtraExpiryRequired"));
    return;
  }
  saving.value = true;
  try {
    const res: any = await grantUserExtraPermission({
      user_id: props.user.id,
      menu_ids: menuIDs,
      expires_at: expiresAt,
      reason: reason.value.trim()
    });
    if (isOk(res)) {
      ElMessage.success(t("permission.userExtraGranted"));
      reason.value = "";
      await load();
      emit("changed");
    } else {
      ElMessage.error(errText(res, t("permission.userExtraSaveFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userExtraSaveFail")));
  } finally {
    saving.value = false;
  }
}

function handleRevoke(item: any) {
  ElMessageBox.confirm(
    t("permission.userExtraRevokeConfirm", { name: item.title }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await revokeUserExtraPermission({
      user_id: props.user.id,
      menu_ids: [item.menu_id]
    });
    if (isOk(res)) {
      ElMessage.success(t("permission.userExtraRevoked"));
      await load();
      emit("changed");
    } else {
      ElMessage.error(errText(res, t("permission.userExtraOpFail")));
    }
  });
}

onMounted(load);
</script>

<template>
  <div v-loading="loading" class="extra-permission">
    <el-alert
      type="info"
      :closable="false"
      show-icon
      :title="t('permission.userExtraHint')"
    />

    <div class="section-title">{{ t("permission.userExtraCurrent") }}</div>
    <el-table :data="grants" size="small" border>
      <el-table-column
        :label="t('permission.userExtraColPermission')"
        min-width="150"
      >
        <template #default="{ row }">
          <div>{{ row.title }}</div>
          <div class="muted">{{ row.permission }}</div>
        </template>
      </el-table-column>
      <el-table-column
        prop="page_title"
        :label="t('permission.userExtraColPage')"
        min-width="110"
      />
      <el-table-column
        :label="t('permission.userExtraExpiresAt')"
        min-width="160"
      >
        <template #default="{ row }">
          {{
            row.expires_at
              ? formatDateTime(row.expires_at)
              : t("permission.userExtraPermanent")
          }}
        </template>
      </el-table-column>
      <el-table-column
        :label="t('permission.userExtraRemaining')"
        min-width="100"
      >
        <template #default="{ row }">{{
          remainingText(row.expires_at)
        }}</template>
      </el-table-column>
      <el-table-column
        prop="reason"
        :label="t('permission.userExtraReason')"
        min-width="140"
        show-overflow-tooltip
      />
      <el-table-column :label="t('common.action')" width="80" align="center">
        <template #default="{ row }">
          <el-link
            v-auth="'permission:user:assignPermission'"
            type="danger"
            underline="never"
            @click="handleRevoke(row)"
            >{{ t("permission.userExtraRevoke") }}</el-link
          >
        </template>
      </el-table-column>
      <template #empty>{{ t("permission.userExtraEmpty") }}</template>
    </el-table>

    <el-divider />

    <div class="section-title">{{ t("permission.userExtraAdd") }}</div>
    <div class="grant-layout">
      <div class="tree-box">
        <el-tree
          ref="treeRef"
          :data="treeData"
          node-key="id"
          show-checkbox
          check-strictly
          default-expand-all
          :props="{
            label: 'displayTitle',
            children: 'children',
            disabled: 'disabled'
          }"
        >
          <template #default="{ data }">
            <span class="tree-node">
              <span>{{ data.displayTitle }}</span>
              <el-tag
                v-if="data.roleGranted"
                size="small"
                type="info"
                class="node-tag"
                >{{ t("permission.userExtraRoleTag") }}</el-tag
              >
              <el-tag
                v-else-if="data.extraGranted"
                size="small"
                type="warning"
                class="node-tag"
                >{{ t("permission.userExtraGrantedTag") }}</el-tag
              >
              <span v-if="data.permission" class="muted node-perm">{{
                data.permission
              }}</span>
            </span>
          </template>
        </el-tree>
      </div>

      <div class="form-box">
        <el-form label-position="top">
          <el-form-item :label="t('permission.userExtraExpiry')">
            <el-radio-group v-model="expiryMode">
              <el-radio
                v-for="option in EXPIRY_OPTIONS"
                :key="option.value"
                :value="option.value"
                >{{ t(option.key) }}</el-radio
              >
            </el-radio-group>
            <el-date-picker
              v-if="expiryMode === 'custom'"
              v-model="customExpiry"
              type="datetime"
              value-format="x"
              :placeholder="t('permission.userExtraCustomPl')"
              class="custom-picker"
            />
          </el-form-item>
          <el-form-item :label="t('permission.userExtraReason')" required>
            <el-input
              v-model="reason"
              maxlength="255"
              show-word-limit
              :placeholder="t('permission.userExtraReasonPl')"
            />
          </el-form-item>
          <el-button type="primary" :loading="saving" @click="handleGrant">{{
            t("permission.userExtraGrant")
          }}</el-button>
        </el-form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.extra-permission {
  padding: 0 4px 24px;
}

.section-title {
  margin: 18px 0 10px;
  font-size: 14px;
  font-weight: 600;
}

.muted {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.grant-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(260px, 1fr);
  gap: 18px;
}

.tree-box {
  max-height: 340px;
  padding: 8px;
  overflow: auto;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-xs, 6px);
}

.tree-node {
  display: inline-flex;
  gap: 6px;
  align-items: center;
  min-width: 0;
}

.node-tag {
  flex: none;
}

.node-perm {
  margin-left: 4px;
}

.custom-picker {
  width: 100%;
  margin-top: 8px;
}

@media (width <= 760px) {
  .grant-layout {
    grid-template-columns: 1fr;
  }
}
</style>
