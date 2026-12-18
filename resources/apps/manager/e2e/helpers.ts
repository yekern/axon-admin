import { expect, type Page } from "@playwright/test";

export async function login(
  page: Page,
  username = "admin",
  password = "admin123456"
): Promise<void> {
  await page.goto("/manager/#/login");
  await page.locator('input[autocomplete="username"]').fill(username);
  await page.locator('input[autocomplete="current-password"]').fill(password);
  await page.locator("button.ax-cta").click();
  await expect(page).toHaveURL(/#\/welcome/, { timeout: 20_000 });
  await expect(page.getByText("工作台总览").first()).toBeVisible();
}

export async function switchLocale(page: Page, label: string): Promise<void> {
  await page.locator(".lang-trigger").first().click();
  await page.getByText(label, { exact: true }).last().click();
}
