<script setup lang="ts">
defineOptions({ name: "OrgPage" });

import { ref, reactive, computed, onMounted, nextTick, h } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Plus,
  Search,
  MoreFilled,
  EditPen,
  UserFilled,
  Delete,
  Download
} from "@element-plus/icons-vue";
import { getUserList, deleteUser, kickUser, resetUser2FA } from "@/api/user";
import { deptTree, deleteDept, type DeptNode } from "@/api/dept";
import { RePagination } from "@/components/RePagination";
import { addDialog } from "@/components/ReDialog";
import { useTablePage } from "@/hooks/useTablePage";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";
import { hasAuth } from "@/router/utils";
import { downloadExport } from "@/utils/download";
import MemberForm from "./member-form.vue";
import DeptForm from "./dept-form.vue";
import ExtraPermission from "./extra-permission.vue";

const { t } = useI18n();

/** 树底部固定项「其他(待设置部门)」的伪节点 key */
const NONE_KEY = "__none__";

const treeRef = ref();
const deptTreeData = ref<DeptNode[]>([]);
const deptKeyword = ref("");
const expandedKeys = ref<string[]>([]);
/** 当前选中:部门 id 或 NONE_KEY(空串=未选中) */
const selectedKey = ref("");
const includeChildren = ref(false);

const isNoneSelected = computed(() => selectedKey.value === NONE_KEY);
const selectedNode = computed<DeptNode | null>(() =>
  isNoneSelected.value ? null : findNode(deptTreeData.value, selectedKey.value)
);
/** 选中真实部门(非「待设置部门」)时才可编辑部门本身 */
const canEditDept = computed(() => !!selectedNode.value);
/** 同上:只有真实部门才有「含子部门」的概念(待设置部门集合固定为空部门用户) */
const canFilterChildren = computed(() => !!selectedNode.value);
const currentNodeName = computed(() =>
  isNoneSelected.value
    ? t("permission.orgNoneDept")
    : selectedNode.value?.name || t("permission.orgMemberListTitle")
);

/** 账号有效期:0=永久;已过期返回 true */
function userExpired(expiresAt?: number) {
  return !!expiresAt && expiresAt * 1000 <= Date.now();
}
function formatUserValidity(expiresAt: number) {
  return new Date(expiresAt * 1000).toLocaleString();
}

function findNode(nodes: DeptNode[], id: string): DeptNode | null {
  for (const node of nodes) {
    if (node.id === id) return node;
    if (node.children?.length) {
      const hit = findNode(node.children, id);
      if (hit) return hit;
    }
  }
  return null;
}

const query = reactive({
  keyword: "",
  status: ""
});

const { tableData, total, loading, paginationRef, fetchList, refreshToFirst } =
  useTablePage<any>(async ({ page, pageSize }) => {
    try {
      const params: any = { page, page_size: pageSize };
      if (query.keyword) params.keyword = query.keyword;
      if (query.status) params.status = query.status;
      if (isNoneSelected.value) {
        params.no_dept = true;
      } else if (selectedKey.value) {
        params.dept_id = selectedKey.value;
        if (includeChildren.value) params.include_children = true;
      }
      const res: any = await getUserList(params);
      if (isOk(res)) {
        return { items: res.data?.items || [], total: res.data?.total || 0 };
      }
      ElMessage.error(errText(res, t("permission.userLoadFail")));
    } catch (error) {
      ElMessage.error(errorMessage(error, t("permission.userLoadFail")));
    }
    return null;
  });

const moreAuths = [
  "permission:user:kick",
  "permission:user:reset2fa",
  "permission:user:delete",
  "permission:user:assignPermission"
];
const extraDrawerVisible = ref(false);
const extraUser = ref<any>(null);
const openExtraPermission = (row: any) => {
  extraUser.value = row;
  extraDrawerVisible.value = true;
};
const onExtraPermissionChanged = () => (paginationRef.value as any)?.refresh();
/** 行内「更多」菜单:无任一操作权限时不渲染空菜单(v-auth 同源判定) */
const canRowMore = computed(() => moreAuths.some(code => hasAuth(code)));

const handleSearch = () => refreshToFirst();
const handleReset = () => {
  query.keyword = "";
  query.status = "";
  refreshToFirst();
};
const handleRefresh = () => (paginationRef.value as any)?.refresh();

/** 导出参数与成员列表同口径(后端忽略分页参数) */
const buildExportParams = () => {
  const params: any = {};
  if (query.keyword) params.keyword = query.keyword;
  if (query.status) params.status = query.status;
  if (isNoneSelected.value) {
    params.no_dept = true;
  } else if (selectedKey.value) {
    params.dept_id = selectedKey.value;
    if (includeChildren.value) params.include_children = true;
  }
  return params;
};

const exporting = ref(false);
const handleExport = async () => {
  exporting.value = true;
  try {
    await downloadExport("user/export", buildExportParams(), "用户列表.xlsx");
  } finally {
    exporting.value = false;
  }
};

// ==================== 左侧部门树 ====================

const loadTree = async () => {
  try {
    const res: any = await deptTree();
    if (isOk(res)) {
      deptTreeData.value = res.data || [];
      expandedKeys.value = deptTreeData.value.map(node => node.id);
      await nextTick();
      if (selectedKey.value && !isNoneSelected.value) {
        // 保留原选中;节点已被删除则回退
        if (findNode(deptTreeData.value, selectedKey.value)) {
          treeRef.value?.setCurrentKey(selectedKey.value, false);
        } else {
          selectedKey.value = "";
        }
      }
    } else {
      ElMessage.error(errText(res, t("permission.deptLoadFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.deptLoadFail")));
  }
};

const filterDeptNode = (value: string, data: DeptNode) =>
  !value || data.name.includes(value);

const handleNodeClick = (data: DeptNode) => {
  selectedKey.value = data.id;
  includeChildren.value = false;
  refreshToFirst();
};

const selectNone = () => {
  selectedKey.value = NONE_KEY;
  includeChildren.value = false;
  treeRef.value?.setCurrentKey(null);
  refreshToFirst();
};

const filterTree = (value: string) => treeRef.value?.filter(value);

onMounted(async () => {
  await loadTree();
  if (!selectedKey.value) {
    const first = deptTreeData.value[0];
    if (first) {
      selectedKey.value = first.id;
      treeRef.value?.setCurrentKey(first.id, false);
    } else {
      selectedKey.value = NONE_KEY;
    }
  }
  refreshToFirst();
});

// ==================== 部门操作 ====================

const openDeptDialog = (
  mode: "create" | "rename" | "leader",
  title: string,
  props: Record<string, any> = {}
) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title,
    width: "520px",
    props: {
      mode,
      onSubmit: (handler: () => Promise<boolean>) => {
        submitHandler = handler;
      },
      ...props
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(DeptForm, options.props),
    beforeSure: async (done, { closeLoading }) => {
      if (submitHandler && (await submitHandler())) {
        done();
      } else {
        closeLoading();
      }
    },
    closeCallBack: ({ args }) => {
      if (args?.command === "sure") {
        loadTree();
        // 改名会影响成员行的部门显示,同步刷新成员列表
        paginationRef.value?.refresh();
      }
    }
  });
};

const handleAddChild = () => {
  openDeptDialog(
    "create",
    t("permission.deptAddChildDialog", { name: selectedNode.value?.name }),
    { parentId: selectedNode.value?.id || "" }
  );
};

const handleRenameDept = () => {
  const node = selectedNode.value;
  if (!node) return;
  // 整节点作为 rowData:后端 update 为整体覆盖(name 必填、sort 无条件写),缺字段会被清空
  openDeptDialog("rename", t("permission.orgRename"), { rowData: node });
};

const handleSetLeader = () => {
  const node = selectedNode.value;
  if (!node) return;
  openDeptDialog("leader", t("permission.orgSetLeader"), { rowData: node });
};

const handleDeleteDept = () => {
  const node = selectedNode.value;
  if (!node) return;
  ElMessageBox.confirm(
    t("permission.deptConfirmDelete", { name: node.name }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await deleteDept(node.id);
    if (isOk(res)) {
      ElMessage.success(t("common.deleteSuccess"));
      selectedKey.value = "";
      await loadTree();
      const first = deptTreeData.value[0];
      selectedKey.value = first ? first.id : NONE_KEY;
      treeRef.value?.setCurrentKey(first ? first.id : null, false);
      refreshToFirst();
    } else {
      ElMessage.error(errText(res, t("common.deleteFail")));
    }
  });
};

// ==================== 成员操作 ====================

const openMemberDialog = (row?: any) => {
  let submitHandler: (() => Promise<boolean>) | null = null;
  addDialog({
    title: row ? t("permission.userEditDialog") : t("permission.userAddDialog"),
    width: "600px",
    props: {
      rowData: row || null,
      presetDeptId: !row && canEditDept.value ? selectedKey.value : "",
      onSubmit: (h: () => Promise<boolean>) => {
        submitHandler = h;
      }
    },
    sureBtnLoading: true,
    contentRenderer: ({ options }) => h(MemberForm, options.props),
    beforeSure: async (done, { closeLoading }) => {
      if (submitHandler && (await submitHandler())) {
        done();
      } else {
        closeLoading();
      }
    },
    closeCallBack: ({ args }) => {
      if (args?.command === "sure") paginationRef.value?.refresh();
    }
  });
};

const handleAddMember = () => openMemberDialog();
const handleEditMember = (row: any) => openMemberDialog(row);

const handleDeleteMember = (row: any) => {
  ElMessageBox.confirm(t("permission.userConfirmDelete"), t("common.hint"), {
    confirmButtonText: t("common.confirm"),
    cancelButtonText: t("common.cancel")
  }).then(async () => {
    const res: any = await deleteUser(row.id);
    isOk(res)
      ? ElMessage.success(t("common.deleteSuccess"))
      : ElMessage.error(errText(res, t("common.deleteFail")));
    paginationRef.value?.refresh();
  });
};

const handleKick = (row: any) => {
  ElMessageBox.confirm(
    t("permission.userKickConfirm", { name: row.username }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await kickUser(row.id);
    if (isOk(res)) {
      ElMessage.success(t("permission.userKicked"));
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("common.opFail")));
    }
  });
};

/** 重置用户两步验证(设备丢失兜底):删除绑定 + 强制下线,需二次确认 */
const handleReset2FA = (row: any) => {
  ElMessageBox.confirm(
    t("permission.userReset2faConfirm", { name: row.username }),
    t("common.hint"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  ).then(async () => {
    const res: any = await resetUser2FA(row.id);
    if (isOk(res)) {
      ElMessage.success(t("permission.userReset2faOk"));
      paginationRef.value?.refresh();
    } else {
      ElMessage.error(errText(res, t("common.opFail")));
    }
  });
};
</script>

<template>
  <PageLayout
    :title="t('permission.orgPageTitle')"
    :desc="t('permission.orgPageDesc')"
  >
    <div class="org-layout">
      <!-- 左侧:搜索 + 部门树 + 其他(待设置部门) -->
      <aside class="org-sidebar">
        <el-input
          v-model="deptKeyword"
          :prefix-icon="Search"
          :placeholder="t('permission.orgSearchDept')"
          clearable
          class="org-dept-search"
          @input="filterTree"
        />
        <div class="org-tree-wrap">
          <el-tree
            ref="treeRef"
            :data="deptTreeData"
            :props="{ label: 'name', children: 'children' }"
            node-key="id"
            highlight-current
            :expand-on-click-node="false"
            :default-expanded-keys="expandedKeys"
            :filter-node-method="filterDeptNode"
            :empty-text="t('permission.deptEmpty')"
            @node-click="handleNodeClick"
          />
        </div>
        <div
          class="org-none-node"
          :class="{ 'is-current': isNoneSelected }"
          @click="selectNone"
        >
          <el-icon class="org-none-icon"><UserFilled /></el-icon>
          <span>{{ t("permission.orgNoneDept") }}</span>
        </div>
      </aside>

      <!-- 右侧:部门信息 + 成员筛选 + 表格 -->
      <section class="org-main">
        <div class="org-main-head">
          <div class="org-main-title">
            <span class="org-node-name">{{ currentNodeName }}</span>
            <span class="org-node-count">{{
              t("permission.orgMemberCount", { count: total })
            }}</span>
          </div>
          <div class="org-main-actions">
            <el-link
              v-auth="'permission:dept:create'"
              :disabled="!canEditDept"
              :icon="Plus"
              underline="never"
              @click="handleAddChild"
              >{{ t("permission.orgAddChild") }}</el-link
            >
            <span class="org-act-sep" />
            <el-link
              v-auth="'permission:dept:update'"
              :disabled="!canEditDept"
              :icon="EditPen"
              underline="never"
              @click="handleRenameDept"
              >{{ t("permission.orgRename") }}</el-link
            >
            <el-link
              v-auth="'permission:dept:update'"
              :disabled="!canEditDept"
              :icon="UserFilled"
              underline="never"
              @click="handleSetLeader"
              >{{ t("permission.orgSetLeader") }}</el-link
            >
            <span class="org-act-sep" />
            <el-link
              v-auth="'permission:dept:delete'"
              :disabled="!canEditDept"
              :icon="Delete"
              underline="never"
              type="danger"
              @click="handleDeleteDept"
              >{{ t("common.delete") }}</el-link
            >
          </div>
        </div>

        <el-form
          :inline="true"
          :model="query"
          size="default"
          class="org-filter"
          @submit.prevent="handleSearch"
        >
          <el-form-item :label="t('permission.userKeyword')">
            <el-input
              v-model="query.keyword"
              :placeholder="t('permission.userKeywordPl')"
              clearable
              @keyup.enter="handleSearch"
              @clear="handleSearch"
            />
          </el-form-item>
          <el-form-item :label="t('common.status')">
            <el-select
              v-model="query.status"
              clearable
              :placeholder="t('common.all')"
              style="width: 130px"
              @change="handleSearch"
            >
              <el-option :label="t('common.enabled')" value="Y" />
              <el-option :label="t('common.disabled')" value="N" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="canFilterChildren">
            <el-checkbox v-model="includeChildren" @change="handleSearch">{{
              t("permission.userIncludeChildren")
            }}</el-checkbox>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">{{
              t("common.query")
            }}</el-button>
            <el-button @click="handleReset">{{ t("common.reset") }}</el-button>
          </el-form-item>
        </el-form>

        <TableBar
          :title="t('permission.orgMemberListTitle')"
          @refresh="handleRefresh"
        >
          <template #buttons>
            <el-button
              v-auth="'permission:user:export'"
              :icon="Download"
              :loading="exporting"
              @click="handleExport"
              >{{ t("common.export") }}</el-button
            >
            <el-button
              v-auth="'permission:user:add'"
              type="primary"
              :icon="Plus"
              @click="handleAddMember"
              >{{ t("permission.orgAddMember") }}</el-button
            >
          </template>

          <DataTable
            :loading="loading"
            :data="tableData"
            row-key="id"
            size="default"
            :empty-text="t('permission.orgMemberEmpty')"
          >
            <el-table-column
              :label="t('permission.userNickname')"
              prop="nickname"
              min-width="120"
            >
              <template #default="{ row }">
                <span v-if="row.nickname">{{ row.nickname }}</span>
                <span v-else class="org-muted">--</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userUsername')"
              prop="username"
              min-width="120"
            />
            <el-table-column
              :label="t('permission.userRole')"
              prop="roles_id"
              min-width="160"
            >
              <template #default="{ row }">
                <div v-if="row.roles && row.roles.length" class="role-tags">
                  <template v-if="row.roles.length <= 1">
                    <el-tag
                      v-for="(role, idx) in row.roles"
                      :key="idx"
                      effect="plain"
                      class="role-tag"
                      >{{ role }}</el-tag
                    >
                  </template>
                  <template v-else>
                    <el-tag effect="plain" class="role-tag">{{
                      row.roles[0]
                    }}</el-tag>
                    <el-popover placement="top" :width="200" trigger="hover">
                      <template #reference>
                        <el-tag effect="plain" class="role-tag more-tag"
                          >+{{ row.roles.length - 1 }}</el-tag
                        >
                      </template>
                      <div class="role-popover">
                        <div class="role-popover-title">
                          {{ t("permission.userAllRoles") }}
                        </div>
                        <div class="role-popover-content">
                          <el-tag
                            v-for="(role, idx) in row.roles"
                            :key="idx"
                            effect="plain"
                            class="role-popover-tag"
                            >{{ role }}</el-tag
                          >
                        </div>
                      </div>
                    </el-popover>
                  </template>
                </div>
                <span v-else class="org-muted">--</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userPosts')"
              prop="post_names"
              min-width="120"
            >
              <template #default="{ row }">
                <span v-if="row.post_names && row.post_names.length">{{
                  row.post_names.join(" / ")
                }}</span>
                <span v-else class="org-muted">--</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userDept')"
              prop="dept_names"
              min-width="140"
            >
              <template #default="{ row }">
                <span v-if="row.dept_names && row.dept_names.length">{{
                  row.dept_names.join(" / ")
                }}</span>
                <span v-else class="org-muted">--</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userMobile')"
              prop="mobile"
              min-width="130"
            >
              <template #default="{ row }">
                <span v-if="row.mobile">{{ row.mobile }}</span>
                <span v-else class="org-muted">--</span>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userValidity')"
              prop="expires_at"
              width="210"
            >
              <template #default="{ row }">
                <el-tag v-if="!row.expires_at" effect="plain" type="info">{{
                  t("permission.userPermanent")
                }}</el-tag>
                <el-tag
                  v-else
                  effect="plain"
                  :type="userExpired(row.expires_at) ? 'danger' : 'warning'"
                >
                  {{ formatUserValidity(row.expires_at) }}
                  <span v-if="userExpired(row.expires_at)">
                    · {{ t("permission.userExpired") }}
                  </span>
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('common.status')"
              prop="status"
              width="100"
            >
              <template #default="{ row }">
                <el-tag
                  effect="dark"
                  :type="row.status === 'Y' ? 'success' : 'danger'"
                  >{{
                    row.status === "Y"
                      ? t("common.enabled")
                      : t("common.disabled")
                  }}</el-tag
                >
              </template>
            </el-table-column>
            <el-table-column
              :label="t('common.action')"
              prop="action"
              width="160"
              align="center"
              fixed="right"
            >
              <template #default="{ row }">
                <el-link
                  v-auth="'permission:user:edit'"
                  type="primary"
                  underline="never"
                  @click="handleEditMember(row)"
                  >{{ t("common.edit") }}</el-link
                >
                <el-dropdown v-if="canRowMore" trigger="click" class="org-more">
                  <el-link
                    type="primary"
                    underline="never"
                    :icon="MoreFilled"
                  />
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item
                        v-auth="'permission:user:assignPermission'"
                        @click="openExtraPermission(row)"
                        >{{ t("permission.userExtraAction") }}</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-if="row.online"
                        v-auth="'permission:user:kick'"
                        @click="handleKick(row)"
                        >{{
                          t("permission.userForceOffline")
                        }}</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-auth="'permission:user:reset2fa'"
                        @click="handleReset2FA(row)"
                        >{{ t("permission.userReset2fa") }}</el-dropdown-item
                      >
                      <el-dropdown-item
                        v-auth="'permission:user:delete'"
                        :disabled="row.username === 'admin'"
                        divided
                        @click="handleDeleteMember(row)"
                        >{{ t("common.delete") }}</el-dropdown-item
                      >
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </template>
            </el-table-column>
          </DataTable>

          <div class="org-pagination">
            <RePagination
              ref="paginationRef"
              v-model:data="tableData"
              v-model:total="total"
              :auto-load="false"
              :fetch-data="fetchList"
            />
          </div>
        </TableBar>
      </section>
    </div>

    <el-drawer
      v-model="extraDrawerVisible"
      :title="
        t('permission.userExtraPermissionTitle', {
          name: extraUser?.nickname || extraUser?.username || ''
        })
      "
      size="760px"
      destroy-on-close
    >
      <ExtraPermission
        v-if="extraUser"
        :user="extraUser"
        @changed="onExtraPermissionChanged"
      />
    </el-drawer>
  </PageLayout>
</template>

<style scoped>
.org-layout {
  display: flex;
  gap: 16px;
  align-items: stretch;
}

.org-sidebar {
  display: flex;
  flex: 0 0 260px;
  flex-direction: column;
  width: 260px;
  padding-right: 12px;
  border-right: 1px solid var(--el-border-color-lighter);
}

.org-dept-search {
  margin-bottom: 8px;
}

.org-tree-wrap {
  flex: 0 1 auto;
  min-height: 0;
  max-height: calc(100vh - 340px);
  overflow: auto;
}

.org-none-node {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 8px 10px;
  margin-top: 8px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  cursor: pointer;
  border-top: 1px solid var(--el-border-color-lighter);
}

.org-none-node:hover {
  background-color: var(--el-fill-color-light);
  border-radius: var(--axon-radius-xs, 6px);
}

.org-none-node.is-current {
  font-weight: 500;
  color: var(--el-color-primary);
  background-color: var(--el-color-primary-light-9);
  border-radius: var(--axon-radius-xs, 6px);
}

.org-none-icon {
  color: var(--el-text-color-secondary);
}

.org-main {
  flex: 1 1 auto;
  min-width: 0;
}

.org-main-head {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 12px;
  margin-bottom: 14px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.org-main-title {
  display: flex;
  gap: 8px;
  align-items: baseline;
}

.org-node-name {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.org-node-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.org-main-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  align-items: center;

  /* 悬停语义:中性动作灰 → 主色蓝(el-link 默认,主题自带);破坏性动作红 → 压深一档。
     注意:本主题 primary 色阶的 dark-2 是浅色(主题浅阶),故 primary 不做覆盖。 */
  .el-link.el-link--danger {
    --el-link-hover-text-color: var(--el-color-danger-dark-2);
  }

  /* 分组分隔线(仅装饰,不承载信息) */
  .org-act-sep {
    width: 1px;
    height: 12px;
    margin: 0 -4px;
    background: var(--el-border-color);
  }
}

.org-filter {
  margin-bottom: 0;
}

.org-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.org-muted {
  color: var(--el-text-color-secondary);
}

.role-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}

.role-tag {
  margin: 0;
  cursor: default;
}

.role-tag.more-tag {
  color: var(--el-color-info);
  cursor: pointer;
  background-color: var(--el-color-info-light-9);
  border-color: var(--el-color-info-light-7);
}

.role-tag.more-tag:hover {
  background-color: var(--el-color-info-light-8);
  border-color: var(--el-color-info-light-6);
}

.role-popover-title {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 500;
  color: var(--el-text-color-secondary);
}

.role-popover-content {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.role-popover-tag {
  margin: 0;
}

.org-more {
  margin-left: 12px;
  vertical-align: middle;
}

@media (width <= 900px) {
  .org-layout {
    flex-direction: column;
  }

  .org-sidebar {
    flex: none;
    width: 100%;
    padding-right: 0;
    padding-bottom: 12px;
    border-right: none;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  .org-tree-wrap {
    max-height: 260px;
  }

  .org-main-head {
    flex-direction: column;
    gap: 8px;
    align-items: flex-start;
  }
}
</style>
