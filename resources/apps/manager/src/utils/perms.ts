import { isString, isIncludeAllChildren } from "@pureadmin/utils";

/** 超级管理员通配符权限 */
export const ALL_PERMS = "*:*:*";

/**
 * 权限码匹配(hasAuth / hasPerms 共用):
 * - 字符串:精确匹配
 * - 数组:**AND** 语义(数组内每个码都存在;pure-admin `isIncludeAllChildren` 语义)
 * - 超级管理员 `*:*:*` 直接放行
 *
 * 需要「任一满足」时不要传数组,用 `hasAnyAuth` / `some(hasAuth)`。
 */
export function matchPerms(
  value: string | Array<string>,
  auths?: Array<string> | null
): boolean {
  if (!value || !auths || auths.length === 0) return false;
  if (Array.isArray(value) && value.length === 0) return false;
  if (auths.length === 1 && auths[0] === ALL_PERMS) return true;
  return isString(value)
    ? auths.includes(value)
    : isIncludeAllChildren(value, auths);
}
