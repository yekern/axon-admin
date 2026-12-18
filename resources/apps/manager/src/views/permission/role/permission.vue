<script setup lang="ts">
import { ref, watch, onMounted, nextTick, computed } from "vue";
import { ElMessage } from "element-plus";
import { getMenuList } from "@/api/menu";
import type { ElTree } from "element-plus";
import { getMenusID, assignPermission } from "@/api/role";
import { useI18n } from "vue-i18n";
import { i18nText } from "@/utils/i18nText";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({
  name: "RolePermissionForm"
});

const { t } = useI18n();

interface Props {
  rowData?: any;
}

const props = withDefaults(defineProps<Props>(), {
  rowData: () => ({})
});

const formData = ref({
  role_id: null as string | null,
  role_name: "",
  permission_ids: [] as (string | number)[]
});

// 校验 rules 用 computed(语言可切换);空权限集合允许提交(后端支持清空)
const rules = computed(() => ({
	role_id: [
		{
			required: true,
			message: t("permission.rolePlSelectRole"),
			trigger: "change"
		}
	],
	permission_ids: [
		{
			validator: (_rule: unknown, value: unknown, callback: (err?: Error) => void) => {
				if (!Array.isArray(value)) {
					callback(new Error(t("permission.rolePlPerms")));
					return;
				}
				callback();
			},
			trigger: "change"
		}
	]
}));

const formRef = ref();
const treeRef = ref<InstanceType<typeof ElTree>>();

// 递归查找节点的所有父节点ID
const getAllParentIds = (
  nodeId: string | number,
  treeData: any[],
  parentIds: (string | number)[] = []
): (string | number)[] | null => {
  for (const node of treeData) {
    if (node.id === nodeId) {
      // 找到目标节点，返回所有父节点ID
      return parentIds;
    }
    if (node.children && node.children.length > 0) {
      // 递归查找子节点，将当前节点ID添加到父节点路径中
      const found = getAllParentIds(nodeId, node.children, [
        ...parentIds,
        node.id
      ]);
      if (found !== null) {
        return found;
      }
    }
  }
  return null;
};

// 收集所有选中节点及其父节点
const collectAllNodeIds = (
  checkedKeys: (string | number)[],
  treeData: any[]
): (string | number)[] => {
  const allIds = new Set<string | number>();

  // 添加所有选中的节点
  checkedKeys.forEach(id => allIds.add(id));

  // 为每个选中的节点添加其所有父节点
  checkedKeys.forEach(id => {
    const parentIds = getAllParentIds(id, treeData);
    if (parentIds) {
      parentIds.forEach(pid => allIds.add(pid));
    }
  });

  return Array.from(allIds);
};

// 同步表单提交数据:树上已勾选节点 + 各自的所有祖先
const syncPermissionIds = () => {
  if (!treeRef.value) return;
  const checkedKeys = treeRef.value.getCheckedKeys(false) as (
    string | number
  )[]; // false 表示连同非叶子节点一起返回
  formData.value.permission_ids = collectAllNodeIds(
    checkedKeys,
    permissionData.value
  );
};

// 处理树节点选中变化。el-tree 的父子联动是双向的(取消子节点会连带把父级改成
// 半选甚至取消)，这里以 check-strictly 关掉内置联动、只保留需要的那一半:
// 1. 勾选某节点 → 联动勾选其全部后代(勾大节点=一次给全，再逐个取消不要的);
//    同时补齐所有祖先(目录/页面是「查看」的载体，缺父级则子权限没有入口);
// 2. 取消某节点 → 只取消它自己与其后代(撤销整个子树);
//    父级/祖先保持勾选不动 —— 取消下级权限不走回头路，查看权限不会跟着丢。
// setChecked(data, checked, deep): deep=true 由 el-tree 递归整棵子树，
// 严格模式下这条路径不会反推父级状态(见 element-plus node.setChecked)。
const handleCheck = (data: any) => {
  const tree = treeRef.value;
  if (!tree) return;

  const node = tree.getNode(data.id);
  if (!node) return;

  if (node.checked) {
    // 先整棵子树置勾，再单独补祖先(deep=false，避免连带勾上祖先的其它子项)
    tree.setChecked(data.id, true, true);
    const parentIds = getAllParentIds(data.id, permissionData.value) || [];
    parentIds.forEach(pid => tree.setChecked(pid, true, false));
  } else {
    tree.setChecked(data.id, false, true);
  }

  syncPermissionIds();
};

// 提交方法，通过 defineExpose 暴露给父组件
const submit = async (): Promise<boolean> => {
	if (!formRef.value) return false;
	if (!treeLoaded.value || !idsLoaded.value) {
		ElMessage.error(t("permission.rolePlPerms"));
		return false;
	}
	return new Promise(resolve => {
		formRef.value.validate(async (valid: boolean) => {
			if (!valid) {
				ElMessage.error(t("permission.rolePlPerms"));
				resolve(false);
				return;
			}
			// 提交口径:树上已勾选节点 + 各自的所有祖先(handleCheck 已保证勾选即带祖先,
			// 这里再收一次兜底历史数据/全选等路径)
			syncPermissionIds();
			try {
				const res: any = await assignPermission(formData.value);
				if (isOk(res)) {
					ElMessage.success(t("permission.roleAssignOk"));
					resolve(true);
				} else {
					ElMessage.error(errText(res, t("common.opFail")));
					resolve(false);
				}
			} catch (error) {
				ElMessage.error(errorMessage(error, t("common.opFail")));
				resolve(false);
			}
		});
	});
};

// 暴露 submit 方法给父组件调用
defineExpose({
  submit
});

const treeLoaded = ref(false);
const idsLoaded = ref(false);
let treePromise: Promise<void> | null = null;

// 拉取角色已分配菜单并回显
const fetchMenusID = async () => {
	idsLoaded.value = false;
	if (!treeLoaded.value || !formData.value.role_id) return;
	try {
		const res = await getMenusID(formData.value.role_id);
		if (!isOk(res)) {
			ElMessage.error(errText(res, t("common.opFail")));
			return;
		}
		const returnedIds = res.data || [];
		// 补齐祖先:历史数据里可能只存了按钮/子页(旧联动逻辑的半选父级被丢弃),
		// 显示与提交口径保持一致;缺父级会导致该角色看不到入口
		const ids = collectAllNodeIds(returnedIds, permissionData.value);
		formData.value.permission_ids = ids;
		await nextTick();
		treeRef.value?.setCheckedKeys(ids, false);
		idsLoaded.value = true;
	} catch (error) {
		ElMessage.error(errorMessage(error, t("common.opFail")));
	}
};

const permissionData = ref([]);
const defaultProps = ref({
  children: "children",
  label: "title"
});

// DB 菜单标题按当前语言展示:递归将 tree 的 title 换为 i18nText 取值
const localizeMenuTitles = (nodes: any[] = []): any[] =>
  nodes.map(node => ({
    ...node,
    title: i18nText(node.title_i18n, node.title),
    children: node.children?.length
      ? localizeMenuTitles(node.children)
      : node.children
  }));

const fetchPermissionData = async () => {
	treeLoaded.value = false;
	try {
		const res = await getMenuList();
		if (!isOk(res) || !Array.isArray(res.data)) {
			ElMessage.error(errText(res, t("common.opFail")));
			return;
		}
		permissionData.value = localizeMenuTitles(res.data);
		treeLoaded.value = true;
	} catch (error) {
		ElMessage.error(errorMessage(error, t("common.opFail")));
	}
};

const ensurePermissionData = () => {
	if (treeLoaded.value) return Promise.resolve();
	if (!treePromise) {
		treePromise = fetchPermissionData().finally(() => {
			treePromise = null;
		});
	}
	return treePromise;
};

// 递归获取所有节点的key
const getAllNodeKeys = (nodes: any[]): (string | number)[] => {
  const keys: (string | number)[] = [];
  const traverse = (items: any[]) => {
    items.forEach(item => {
      keys.push(item.id);
      if (item.children && item.children.length > 0) {
        traverse(item.children);
      }
    });
  };
  traverse(nodes);
  return keys;
};

// 展开全部
const handleExpandAll = () => {
  if (!treeRef.value) return;
  const allKeys = getAllNodeKeys(permissionData.value);
  allKeys.forEach(key => {
    treeRef.value?.store?.nodesMap[key]?.expand();
  });
};

// 折叠全部
const handleCollapseAll = () => {
  if (!treeRef.value) return;
  const allKeys = getAllNodeKeys(permissionData.value);
  allKeys.forEach(key => {
    treeRef.value?.store?.nodesMap[key]?.collapse();
  });
};

// 全选
const handleCheckAll = () => {
  if (!treeRef.value) return;
  const allKeys = getAllNodeKeys(permissionData.value);
  treeRef.value.setCheckedKeys(allKeys, false);
  syncPermissionIds();
};

// 取消全选
const handleUncheckAll = () => {
  if (!treeRef.value) return;
  treeRef.value.setCheckedKeys([], false);
  syncPermissionIds();
};

let mounted = false;
watch(
	() => props.rowData,
	async rowData => {
		if (!rowData) return;
		formData.value = {
			role_name: rowData.name,
			role_id: rowData.id,
			permission_ids: []
		};
		idsLoaded.value = false;
		if (treeRef.value) {
			treeRef.value.setCheckedKeys([], false);
		}
		if (!mounted) return;
		await ensurePermissionData();
		await nextTick();
		await fetchMenusID();
	},
	{ immediate: true }
);

onMounted(async () => {
	mounted = true;
	await ensurePermissionData();
	await nextTick();
	if (props.rowData?.id) {
		await fetchMenusID();
	}
});
</script>

<template>
  <!-- 角色权限分配表单 -->
  <el-form
    ref="formRef"
    :model="formData"
    :rules="rules"
    label-width="auto"
    class="permission-form"
  >
    <el-form-item :label="t('permission.roleName')" prop="role_name">
      <el-input
        v-model="formData.role_name"
        disabled
        :placeholder="t('permission.rolePlName')"
      />
    </el-form-item>
    <el-form-item
      :label="t('permission.rolePermMenu')"
      prop="permission_ids"
      class="permission-tree-item"
    >
      <div class="tree-toolbar">
        <el-button size="small" @click="handleExpandAll">{{
          t("permission.roleExpandAll")
        }}</el-button>
        <el-button size="small" @click="handleCollapseAll">{{
          t("permission.roleCollapseAll")
        }}</el-button>
        <el-button size="small" @click="handleCheckAll">{{
          t("permission.roleCheckAll")
        }}</el-button>
        <el-button size="small" @click="handleUncheckAll">{{
          t("permission.roleUncheckAll")
        }}</el-button>
      </div>
      <div class="tree-container" v-loading="!treeLoaded || !idsLoaded">
        <!-- check-strictly:关掉 el-tree 内置的双向联动，改由 handleCheck 实现单向联动——
             勾选节点会联动勾选其全部后代(勾大节点=一次给全)，取消节点只清自己与后代、
             父级与祖先保持勾选不动(取消下级权限不会连查看一起收回)。 -->
        <el-tree
          ref="treeRef"
          :data="permissionData"
          :props="defaultProps"
          node-key="id"
          show-checkbox
          check-strictly
          :default-expand-all="false"
          @check="handleCheck"
        />
      </div>
    </el-form-item>
  </el-form>
</template>

<style lang="scss" scoped>
.permission-form {
  padding: 0 4px;

  .permission-tree-item {
    :deep(.el-form-item__content) {
      display: block;
    }
  }

  .tree-toolbar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;
  }

  .tree-container {
    width: 100%;
    max-height: calc(100vh - 280px);
    padding: 8px;
    overflow-y: auto;
    border: 1px solid var(--el-border-color-light);
    border-radius: var(--axon-radius-xs, 6px);

    :deep(.el-tree) {
      background: transparent;

      .el-tree-node__content {
        height: 32px;
      }
    }
  }
}
</style>
