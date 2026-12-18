import { expect, test } from "@playwright/test";
import { login } from "./helpers";

test("weak password keeps add-user dialog open with entered values", async ({
  page
}) => {
  await login(page);
  await page.goto("/manager/#/system/org");
  await expect(page.getByText("组织架构").first()).toBeVisible();

  await page.getByRole("button", { name: "新增成员" }).click();
  const dialog = page.locator(".el-dialog").filter({ hasText: "新增用户" });
  await expect(dialog).toBeVisible();

  const field = (label: string) =>
    dialog.locator(".el-form-item").filter({ hasText: label }).locator("input").first();

  await field("用户名").fill("e2e_weak_user");
  await field("昵称").fill("E2E 弱密码");
  await field("密码").fill("123");
  await dialog.getByRole("button", { name: "确定" }).click();

  await expect(page.locator(".el-message").last()).toBeVisible();
  await expect(dialog).toBeVisible();
  await expect(field("用户名")).toHaveValue("e2e_weak_user");
  await expect(field("昵称")).toHaveValue("E2E 弱密码");
  await expect(field("密码")).toHaveValue("123");

  await dialog.getByRole("button", { name: "取消" }).click();
  await expect(dialog).toBeHidden();
});
