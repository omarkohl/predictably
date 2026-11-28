import { expect, test } from "@playwright/test";

import { answerAndLock, createTwoQuestionSession, logInAsAdmin } from "./helpers";

test("after locking, a predictor waits, sees who is done and adds a late person", async ({
  page,
  browser,
}) => {
  const title = `Waiting night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben", "Cy"]);
  const ben = await answerAndLock(browser, code, "Ben");
  const ana = await answerAndLock(browser, code, "Ana");

  await expect(ana.getByRole("heading", { level: 2, name: "Ben" })).toBeVisible();
  await ana.getByRole("button", { name: "I'm tired, lock now (2 left at default)" }).click();
  await ana
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();

  await expect(ana.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
  const status = ana.getByRole("table", { name: "Who is done" });
  await expect(status.getByRole("row", { name: "Ana (you) Yes Yes" })).toBeVisible();
  await expect(status.getByRole("row", { name: "Ben Yes No" })).toBeVisible();
  await expect(status.getByRole("row", { name: "Cy No No" })).toBeVisible();
  await expect(ana.getByText(/new person/)).toHaveCount(0);

  const cy = await answerAndLock(browser, code, "Cy");
  await expect(cy.getByRole("navigation", { name: "Persons" }).getByRole("button")).toHaveCount(2);
  await expect(status.getByRole("row", { name: "Cy Yes No" })).toBeVisible();
  await expect(ana.getByText("1 new person to predict")).toBeVisible();

  await ana.getByRole("button", { name: "Predict now" }).click();
  await expect(ana.getByRole("heading", { level: 2, name: "Cy" })).toBeVisible();
  await expect(ana.getByRole("navigation", { name: "Persons" }).getByRole("button")).toHaveCount(1);
  await ana.getByRole("button", { name: "Likely Coffee" }).click();
  await ana.getByRole("button", { name: "Not now" }).click();
  await ana.getByRole("button", { name: "Predict now" }).click();
  await ana
    .getByRole("navigation", { name: "Questions" })
    .getByRole("button", { name: "Tea or coffee?" })
    .click();
  await expect(ana.getByRole("spinbutton", { name: "Cy probability for Coffee" })).toHaveValue(
    "80",
  );
  await ana.getByRole("button", { name: "Next question" }).click();
  await ana.getByRole("button", { name: "Lock predictions" }).click();
  await ana
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();
  await expect(ana.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
  await expect(ana.getByText("1 new person to predict")).toHaveCount(0);

  await page.getByRole("button", { name: "End session" }).click();
  await page
    .getByRole("dialog", { name: `End “${title}”?` })
    .getByRole("button", { name: "End session" })
    .click();
  await expect(ben.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
  await expect(ben.getByText("The session has ended.")).toBeVisible();
  await expect(ben.getByRole("slider")).toHaveCount(0);
  await expect(ana.getByText("The session has ended.")).toBeVisible();
});
