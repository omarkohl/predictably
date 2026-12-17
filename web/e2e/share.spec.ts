import { expect, test } from "@playwright/test";

import { createTwoQuestionSession, logInAsAdmin, newPhone } from "./helpers";

test("the admin copies the session link and a participant opens it", async ({ page, browser }) => {
  const title = `Shared link ${String(Date.now())}`;
  await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await logInAsAdmin(page);
  await createTwoQuestionSession(page, title, ["Ana", "Ben"]);

  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByRole("status")).toHaveText("Link copied");

  const pasted = await page.evaluate<string>("navigator.clipboard.readText()");
  const phone = await newPhone(browser);
  await phone.goto(pasted);
  await expect(phone.getByRole("heading", { name: title })).toBeVisible();
});
