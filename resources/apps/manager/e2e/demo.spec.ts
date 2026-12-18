import { expect, test } from "@playwright/test";

test("demo login hint shows credentials and one-click fill signs in", async ({
  page
}) => {
  await page.goto("/manager/#/login");
  const box = page.locator(".demo-box");
  await expect(box).toBeVisible({ timeout: 15_000 });
  await expect(box).toContainText("演示环境体验账号");
  await expect(box).toContainText("demo");
  await expect(box).toContainText("Demo@123456");

  await box.getByRole("button", { name: "一键填入" }).click();
  await expect(page.locator('input[autocomplete="username"]')).toHaveValue(
    "demo"
  );
  await expect(
    page.locator('input[autocomplete="current-password"]')
  ).toHaveValue("Demo@123456");

  await page.locator("button.ax-cta").click();
  await expect(page).toHaveURL(/#\/welcome/, { timeout: 20_000 });
  await expect(page.getByText("工作台总览").first()).toBeVisible();
});
