import { expect, test, type Page } from "@playwright/test";

import { answerAndLock, createTwoQuestionSession, logInAsAdmin } from "./helpers";

async function lockWhenTired(phone: Page, left: number) {
  await phone
    .getByRole("button", { name: `I'm tired, lock now (${String(left)} left at default)` })
    .click();
  await phone
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();
  await expect(phone.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
}

async function moveTo(page: Page, button: string, confirm: string) {
  await page.getByRole("button", { name: button }).click();
  await page.getByRole("dialog").getByRole("button", { name: confirm }).click();
}

test("after the reveal each participant sees their own results and the group's", async ({
  page,
  browser,
}) => {
  const title = `Results night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben"]);
  const ben = await answerAndLock(browser, code, "Ben");
  const ana = await answerAndLock(browser, code, "Ana");
  await ana.getByRole("button", { name: "Likely Tea" }).click();
  await lockWhenTired(ana, 1);
  await expect(ben.getByRole("button", { name: /I'm tired/ })).toBeVisible();
  await lockWhenTired(ben, 2);

  await moveTo(page, "End session", "End session");
  await moveTo(page, "Reveal results", "Reveal to everyone");

  await expect(ana.getByRole("tab", { name: "Me" })).toHaveAttribute("aria-selected", "true");
  const me = ana.getByRole("tabpanel", { name: "Me" });
  await expect(me.getByText("0.29", { exact: true })).toBeVisible();
  await expect(me.getByText("Rank 1 of 2", { exact: true })).toBeVisible();
  await expect(me).toContainText("0.21 better than a “no idea” guess (0.50)");
  const best = me.getByRole("list", { name: "Best calls" });
  await expect(best.getByRole("listitem").first()).toContainText("Ben · Tea or coffee?");
  await expect(best.getByRole("listitem").first()).toContainText("Answered Tea: you gave it 80%");
  await expect(
    me.getByRole("list", { name: "Biggest misses" }).getByRole("listitem").first(),
  ).toContainText("Ben · One box or two?");

  await ana.getByRole("tab", { name: "Group" }).click();
  const group = ana.getByRole("tabpanel", { name: "Group" });
  await expect(
    group.getByRole("list", { name: "Tea or coffee?" }).getByRole("listitem"),
  ).toHaveText([/^Tea\s*2$/, /^Coffee\s*0$/]);
  const ranking = group.getByRole("list", { name: "Ranking" });
  await expect(ranking.getByRole("listitem")).toHaveText([
    /^1\s*Ana \(you\)\s*0\.29$/,
    /^2\s*Ben\s*0\.50$/,
  ]);
  await expect(ranking.getByRole("separator", { name: "“No idea” guess 0.50" })).toBeVisible();
  await expect(group.getByRole("term")).toHaveText(["Most predictable", "Least predictable"]);
  await expect(group.getByRole("definition")).toHaveText([
    /^Ben\s*score 0\.29$/,
    /^Ana\s*score 0\.50$/,
  ]);

  await expect(ben.getByRole("tabpanel", { name: "Me" })).toContainText("Rank 2 of 2");
  await expect(ben.getByRole("tabpanel", { name: "Me" })).toContainText(
    "the same as a “no idea” guess",
  );

  await ben.getByRole("tab", { name: "Me" }).focus();
  await ben.keyboard.press("ArrowRight");
  await expect(ben.getByRole("tab", { name: "Group" })).toBeFocused();
  await expect(ben.getByRole("tab", { name: "Group" })).toHaveAttribute("aria-selected", "true");
  await expect(ben.getByRole("tabpanel", { name: "Me" })).toBeHidden();

  await moveTo(page, "Hide results", "Hide results");
  await expect(ana.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
});
