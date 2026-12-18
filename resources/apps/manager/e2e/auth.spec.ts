import { expect, test } from "@playwright/test";
import { login, switchLocale } from "./helpers";

test("login rejects invalid credentials then succeeds with admin", async ({
  page
}) => {
  await page.goto("/manager/#/login");
  await page.locator('input[autocomplete="username"]').fill("e2e_missing_user");
  await page
    .locator('input[autocomplete="current-password"]')
    .fill("definitely-wrong");
  await page.locator("button.ax-cta").click();
  await expect(page.locator(".el-message").last()).toBeVisible();
  await expect(page).toHaveURL(/#\/login/);

  await page.locator('input[autocomplete="username"]').fill("admin");
  await page
    .locator('input[autocomplete="current-password"]')
    .fill("admin123456");
  await page.locator("button.ax-cta").click();
  await expect(page).toHaveURL(/#\/welcome/, { timeout: 20_000 });
  await expect(page.getByText("工作台总览").first()).toBeVisible();
});

test("sidebar and menu list follow locale switching", async ({ page }) => {
  await login(page);
  await expect(page.getByText("系统管理").first()).toBeVisible();

  await switchLocale(page, "English");
  await expect(page.getByText("System", { exact: true }).first()).toBeVisible();

  await page.goto("/manager/#/system/menu");
  await expect(page.getByText("Menu List").first()).toBeVisible();
  await expect(page.getByText("System", { exact: true }).first()).toBeVisible();
  await expect(
    page.getByText("Menu Management", { exact: true }).first()
  ).toBeVisible();

  await switchLocale(page, "简体中文");
  await expect(page.getByText("系统管理").first()).toBeVisible();
  await expect(page.getByText("菜单列表").first()).toBeVisible();
  await expect(page.getByText("菜单管理").first()).toBeVisible();
  await expect(
    page.getByText("Menu Management", { exact: true })
  ).toHaveCount(0);
});
