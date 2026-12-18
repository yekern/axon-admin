import { expect, test } from "@playwright/test";
import { login } from "./helpers";

test("monitor page shows real CPU metrics and system log tail", async ({
  page
}) => {
  await login(page);
  await page.goto("/manager/#/monitor/info");
  await expect(page.getByText("进程 CPU(归一)").first()).toBeVisible({
    timeout: 20_000
  });

  const procCard = page
    .locator(".kpi-card")
    .filter({ hasText: "进程 CPU(归一)" });
  const hostCard = page.locator(".kpi-card").filter({ hasText: "主机 CPU" });
  await expect(procCard).toContainText(/\d+(\.\d+)?%/);
  await expect(hostCard).toContainText(/\d+(\.\d+)?%/);

  await page.goto("/manager/#/monitor/log");
  await expect(page.getByText("系统日志").first()).toBeVisible();
  await expect(page.getByText("app.log").first()).toBeVisible({
    timeout: 15_000
  });
  await expect(page.getByText(/access|cron: job start/).first()).toBeVisible({
    timeout: 15_000
  });
});
