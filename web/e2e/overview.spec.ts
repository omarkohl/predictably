import { expect, test } from "@playwright/test";

import { answerAndLock, createTwoQuestionSession, logInAsAdmin, newPhone } from "./helpers";

test("the host follows who is done, looks at one person's values on request and ends early", async ({
  page,
  browser,
}) => {
  const title = `Overview night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben", "Cy"]);
  const overview = page.getByRole("region", { name: "Overview" });
  const row = (name: string) =>
    overview.getByRole("listitem").filter({ has: page.getByText(name, { exact: true }) });
  await expect(row("Ana").getByText("Not answered", { exact: true })).toBeVisible();
  await expect(row("Ana").getByText("Name not chosen yet")).toBeVisible();

  await answerAndLock(browser, code, "Ben");
  const ana = await answerAndLock(browser, code, "Ana");
  await expect(row("Ben").getByText("Answered", { exact: true })).toBeVisible();
  await expect(row("Ben").getByText("Not predicted", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Release Ben’s name" })).toBeVisible();

  await ana
    .getByRole("navigation", { name: "Persons" })
    .getByRole("button", { name: /^Ben/ })
    .click();
  await expect(ana.getByRole("heading", { level: 2, name: "Ben" })).toBeVisible();
  await ana.getByRole("button", { name: "Likely Coffee" }).click();
  await ana.getByRole("button", { name: "I'm tired, lock now (3 left at default)" }).click();
  await ana
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();
  await expect(row("Ana").getByText("Predicted", { exact: true })).toBeVisible();
  await answerAndLock(browser, code, "Cy");
  await expect(row("Ana").getByText("predicted 1 of 2")).toBeVisible();

  await row("Ana").getByRole("button", { name: "Show values of Ana" }).click();
  const warning = page.getByRole("dialog", { name: "Show the values of Ana?" });
  await expect(warning).toContainText(
    "You are a participant. This shows the data of Ana before the reveal.",
  );
  await warning.getByRole("button", { name: "Show values" }).click();
  const values = page.getByRole("dialog", { name: "Values of Ana" });
  const tea = values.getByRole("group", { name: "Tea or coffee?" });
  await expect(tea).toContainText("Answer: Tea");
  await expect(tea.getByRole("listitem")).toHaveText(["Ben: Tea 20% · Coffee 80%"]);
  await expect(values.getByRole("group", { name: "One box or two?" })).toContainText(
    "No locked predictions",
  );
  await values.getByRole("button", { name: "Close" }).click();
  await expect(values).toHaveCount(0);

  const otherDevice = await newPhone(browser);
  await logInAsAdmin(otherDevice);
  await otherDevice.getByRole("link", { name: title, exact: true }).click();
  await otherDevice.getByRole("button", { name: "End session" }).click();
  await otherDevice
    .getByRole("dialog", { name: `End “${title}”?` })
    .getByRole("button", { name: "End session" })
    .click();
  await expect(page.getByRole("region", { name: "Session state" })).toContainText("Ended");
  await expect(page.getByRole("button", { name: "Reveal results" })).toBeVisible();
  await expect(row("Ben").getByText("Not predicted", { exact: true })).toBeVisible();
});
