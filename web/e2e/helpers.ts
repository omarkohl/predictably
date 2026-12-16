import { expect, test, type Browser, type Page } from "@playwright/test";

export async function logInAsAdmin(page: Page) {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();
  await page.getByLabel("Password", { exact: true }).fill("e2e");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
}

export async function newPhone(browser: Browser): Promise<Page> {
  const { viewport, isMobile, hasTouch, deviceScaleFactor, baseURL } = test.info().project.use;
  const context = await browser.newContext({
    ...(viewport === undefined ? {} : { viewport }),
    ...(isMobile === undefined ? {} : { isMobile }),
    ...(hasTouch === undefined ? {} : { hasTouch }),
    ...(deviceScaleFactor === undefined ? {} : { deviceScaleFactor }),
    ...(baseURL === undefined ? {} : { baseURL }),
  });
  return context.newPage();
}

export async function joinWithCode(page: Page, code: string) {
  await page.goto("/");
  await page.getByLabel("Session code").fill(code);
  await page.getByRole("button", { name: "Join" }).click();
}
