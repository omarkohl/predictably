import { expect, type Page } from "@playwright/test";

export async function logInAsAdmin(page: Page) {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();
  await page.getByLabel("Password", { exact: true }).fill("e2e");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
}
