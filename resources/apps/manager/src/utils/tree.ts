/**
 * @description 创建层级关系
 * @param tree 树
 * @param pathList 每一项的id组成的数组
 * @returns 创建层级关系后的树
 */
export const buildHierarchyTree = (tree: any[], pathList = []): any => {
  if (!Array.isArray(tree)) {
    console.warn("tree must be an array");
    return [];
  }
  if (!tree || tree.length === 0) return [];
  for (const [key, node] of tree.entries()) {
    node.id = key;
    node.parentId = pathList.length ? pathList[pathList.length - 1] : null;
    node.pathList = [...pathList, node.id];
    const hasChildren = node.children && node.children.length > 0;
    if (hasChildren) {
      buildHierarchyTree(node.children, node.pathList);
    }
  }
  return tree;
};

/**
 * @description 递归禁用树中的指定节点（可选择是否禁用子节点）
 * @param treeList 树形数据数组
 * @param excludeId 要禁用的节点ID
 * @param idKey 节点ID的字段名，默认为 'id'
 * @param childrenKey 子节点数组的字段名，默认为 'children'
 * @param disableChildren 是否同时禁用子节点，默认为 false（只禁用当前节点，不禁用子节点）
 * @returns 禁用后的树形数据
 *
 * @example
 * // 只禁用ID为 '123' 的节点本身，不禁用子节点（允许将节点移动到子节点下）
 * const disabledTree = disableTreeNode(treeData, '123');
 *
 * // 禁用ID为 '123' 的节点及其所有子节点
 * const disabledTree = disableTreeNode(treeData, '123', 'id', 'children', true);
 *
 * // 自定义字段名
 * const disabledTree = disableTreeNode(treeData, '123', 'nodeId', 'childNodes');
 */
export const disableTreeNode = (
  treeList: any[],
  excludeId: string | number | null,
  idKey: string = "id",
  childrenKey: string = "children",
  disableChildren: boolean = false
): any[] => {
  if (!excludeId) {
    return treeList;
  }

  if (!Array.isArray(treeList)) {
    console.warn("treeList must be an array");
    return [];
  }

  return treeList.map((node: any) => {
    const nodeCopy = { ...node };

    // 如果当前节点的 id 等于要排除的 id，则禁用
    if (node[idKey] === excludeId) {
      nodeCopy.disabled = true;

      // 如果禁用子节点，则递归禁用所有子节点
      if (
        disableChildren &&
        node[childrenKey] &&
        Array.isArray(node[childrenKey]) &&
        node[childrenKey].length > 0
      ) {
        nodeCopy[childrenKey] = disableTreeNode(
          node[childrenKey],
          excludeId,
          idKey,
          childrenKey,
          disableChildren
        );
      }
      // 如果不禁用子节点，子节点保持原样（不递归处理，直接返回原数组）
    } else {
      // 如果当前节点不是要禁用的节点，继续递归查找子节点
      if (
        node[childrenKey] &&
        Array.isArray(node[childrenKey]) &&
        node[childrenKey].length > 0
      ) {
        nodeCopy[childrenKey] = disableTreeNode(
          node[childrenKey],
          excludeId,
          idKey,
          childrenKey,
          disableChildren
        );
      }
    }

    return nodeCopy;
  });
};
