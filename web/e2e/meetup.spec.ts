import { expect, test, type Page } from "@playwright/test";

import {
  answerAndLock,
  answerAndLockOn,
  createTwoQuestionSession,
  lockWhenTired,
  logInAsAdmin,
  moveTo,
} from "./helpers";

type Guesses = Record<string, readonly [string, string]>;

async function predictEveryone(phone: Page, guesses: Guesses) {
  const names = Object.keys(guesses);
  const target = phone.getByRole("heading", { level: 2 });
  await expect(phone.getByRole("heading", { name: "Tea or coffee?" })).toBeVisible();
  await expect(target).toHaveText(new RegExp(`^(${names.join("|")})$`));
  const first = ((await target.textContent()) ?? "").trim();
  const second = names.find((name) => name !== first);
  const firstGuess = guesses[first];
  const secondGuess = second === undefined ? undefined : guesses[second];
  if (second === undefined || firstGuess === undefined || secondGuess === undefined) {
    throw new Error(`Expected two targets with guesses, got ${names.join(", ")}`);
  }
  for (const [question, last] of [
    [0, "Next question"],
    [1, "Lock predictions"],
  ] as const) {
    await expect(phone.getByRole("heading", { level: 2, name: first })).toBeVisible();
    await phone.getByRole("button", { name: `Likely ${firstGuess[question]}` }).click();
    await phone.getByRole("button", { name: `Next: ${second}` }).click();
    await expect(phone.getByRole("heading", { level: 2, name: second })).toBeVisible();
    await phone.getByRole("button", { name: `Likely ${secondGuess[question]}` }).click();
    await phone.getByRole("button", { name: last }).click();
  }
  await phone
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();
  await expect(phone.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
}

test("a whole meetup: the host runs the session and takes part, two guests join, all see the results", async ({
  page,
  browser,
}) => {
  const title = `Meetup night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben", "Cleo"]);

  const [beamer] = await Promise.all([
    page.waitForEvent("popup"),
    page.getByRole("link", { name: "Beamer view" }).click(),
  ]);
  await beamer.setViewportSize({ width: 1920, height: 1080 });
  await expect(beamer.getByRole("heading", { name: title, level: 1 })).toBeVisible();
  await expect(beamer.getByText(code, { exact: true })).toBeVisible();
  const done = beamer.getByRole("list", { name: "Who is done" });

  const host = await page.context().newPage();
  await answerAndLockOn(host, code, "Ana", ["Tea", "One box"]);
  const ben = await answerAndLock(browser, code, "Ben", ["Coffee", "Two boxes"]);
  const cleo = await answerAndLock(browser, code, "Cleo", ["Tea", "One box"]);

  await predictEveryone(host, { Ben: ["Coffee", "Two boxes"], Cleo: ["Tea", "One box"] });
  await predictEveryone(ben, { Ana: ["Coffee", "Two boxes"], Cleo: ["Coffee", "Two boxes"] });
  await lockWhenTired(cleo, 4);

  await expect(done.getByRole("listitem")).toHaveText([
    /^Ana\s*answered\s*predicted/,
    /^Ben\s*answered\s*predicted/,
    /^Cleo\s*answered\s*predicted/,
  ]);
  const overview = page.getByRole("region", { name: "Overview" });
  for (const name of ["Ana", "Ben", "Cleo"]) {
    const row = overview
      .getByRole("listitem")
      .filter({ has: page.getByText(name, { exact: true }) });
    await expect(row.getByText("Predicted", { exact: true })).toBeVisible();
  }

  await moveTo(page, "End session", "End session");
  await moveTo(page, "Reveal results", "Reveal to everyone");

  const me = (phone: Page) => phone.getByRole("tabpanel", { name: "Me" });
  await expect(me(host).getByRole("region", { name: "Your score" })).toContainText("0.08");
  await expect(me(host)).toContainText("Rank 1 of 3");
  await expect(me(host)).toContainText("0.42 better than a “no idea” guess (0.50)");
  await expect(me(cleo)).toContainText("Rank 2 of 3");
  await expect(me(cleo)).toContainText("the same as a “no idea” guess");
  await expect(me(ben)).toContainText("Rank 3 of 3");
  await expect(me(ben)).toContainText("0.78 worse than a “no idea” guess (0.50)");

  const results = page.getByRole("region", { name: "Results" });
  await expect(
    results.getByRole("tabpanel", { name: "Group" }).getByRole("list", { name: "Ranking" }),
  ).toContainText("Ana");

  for (const counter of ["1 / 4", "2 / 4", "3 / 4"]) {
    await expect(beamer.getByText(counter)).toBeVisible();
    await beamer.keyboard.press("ArrowRight");
  }
  const ranking = beamer.getByRole("list", { name: "Ranking" });
  await expect(ranking.getByRole("listitem")).toHaveText([
    /^1\s*Ana\s*0\.08$/,
    /^2\s*Cleo\s*0\.50$/,
    /^3\s*Ben\s*1\.28$/,
  ]);
});
