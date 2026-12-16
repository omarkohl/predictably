import { expect, test } from "@playwright/test";

test("the start page opens on a phone", async ({ page }) => {
  await page.goto("/");

  await expect(page.getByRole("heading", { name: "Predictably" })).toBeVisible();
  await expect(page.getByText("How well can you predict your friends?")).toBeVisible();
});
