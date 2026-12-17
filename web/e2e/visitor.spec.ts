import { expect, test } from "@playwright/test";

import {
  answerAndLock,
  createTwoQuestionSession,
  joinWithCode,
  lockWhenTired,
  logInAsAdmin,
  moveTo,
  newPhone,
} from "./helpers";

test("after the reveal a visitor without a name picks whose results the Me tab shows", async ({
  page,
  browser,
}) => {
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, `Visitors ${String(Date.now())}`, [
    "Ana",
    "Ben",
  ]);
  await answerAndLock(browser, code, "Ben");
  const ana = await answerAndLock(browser, code, "Ana");
  await ana.getByRole("button", { name: "Likely Tea" }).click();
  await lockWhenTired(ana, 1);
  await moveTo(page, "End session", "End session");
  await moveTo(page, "Reveal results", "Reveal to everyone");

  const visitor = await newPhone(browser);
  await joinWithCode(visitor, code);
  const me = visitor.getByRole("tabpanel", { name: "Me" });
  await expect(me.getByRole("heading", { name: "Who are you?" })).toBeVisible();
  await me.getByRole("button", { name: "Ana" }).click();
  await expect(me.getByText("Rank 1 of 1", { exact: true })).toBeVisible();

  await visitor.reload();
  await expect(me.getByText("Rank 1 of 1", { exact: true })).toBeVisible();
  await visitor.getByRole("tab", { name: "Group" }).click();
  await expect(visitor.getByRole("list", { name: "Ranking" }).getByRole("listitem")).toHaveText([
    /^1\s*Ana \(you\)/,
  ]);

  await visitor.getByRole("tab", { name: "Me" }).click();
  await me.getByRole("button", { name: "Not Ana?" }).click();
  await me.getByRole("button", { name: "Ben" }).click();
  await expect(me.getByText("No score for you")).toBeVisible();
  await expect(me).toContainText("You did not lock your predictions");
  await expect(me.getByRole("button", { name: "Not Ben?" })).toBeVisible();

  await expect(ana.getByRole("tabpanel", { name: "Me" })).toContainText("Rank 1 of 1");
  await expect(ana.getByRole("button", { name: /^Not / })).toHaveCount(0);
});
