import { expect, test } from "@playwright/test";

test("the admin logs in, stays logged in after a reload, and logs out", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();

  await expect(page.getByRole("heading", { name: "Admin login" })).toBeVisible();
  const password = page.getByLabel("Password", { exact: true });
  await password.fill("wrong");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("alert")).toHaveText("Wrong password. Try again.");

  await password.fill("e2e");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();

  await page.reload();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();

  await page.getByRole("button", { name: "Log out" }).click();
  await expect(page.getByRole("heading", { name: "Admin login" })).toBeVisible();
  await page.reload();
  await expect(page.getByRole("heading", { name: "Admin login" })).toBeVisible();
});

test("the password can be typed right away on the login page", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();
  await expect(page.getByRole("heading", { name: "Admin login" })).toBeVisible();

  await page.keyboard.type("e2e");
  await page.keyboard.press("Enter");

  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
});

test("the password can be shown while typing it on a phone", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();
  const password = page.getByLabel("Password", { exact: true });
  await password.fill("e2e");

  await page.getByRole("button", { name: "Show password" }).click();

  await expect(password).toHaveAttribute("type", "text");
  await page.getByRole("button", { name: "Hide password" }).click();
  await expect(password).toHaveAttribute("type", "password");
});
