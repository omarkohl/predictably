import { expect, test } from "@playwright/test";

import {
  answerAndLock,
  createTwoQuestionSession,
  lockWhenTired,
  logInAsAdmin,
  moveTo,
} from "./helpers";

test("the beamer shows the code and who is done, then the results page by page", async ({
  page,
  browser,
}) => {
  const title = `Beamer night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben"]);
  const [popup] = await Promise.all([
    page.waitForEvent("popup"),
    page.getByRole("link", { name: "Beamer view" }).click(),
  ]);
  await expect(popup.getByRole("heading", { name: title, level: 1 })).toBeVisible();
  await popup.close();
  const beamer = await browser.newContext({ viewport: { width: 1920, height: 1080 } });
  const screen = await beamer.newPage();
  await screen.goto(`/${code}/screen`);

  await expect(screen.getByRole("heading", { name: title, level: 1 })).toBeVisible();
  await expect(screen.getByText(code, { exact: true })).toBeVisible();
  await expect(
    screen.getByRole("img", { name: /^QR code for http.*\/[a-z0-9]{5}$/ }),
  ).toBeVisible();
  await expect(screen.getByRole("button")).toHaveCount(0);
  const done = screen.getByRole("list", { name: "Who is done" });
  await expect(done.getByRole("listitem")).toHaveText([
    /^Ana\s*not answered yet\s*not predicted yet/,
    /^Ben\s*not answered yet\s*not predicted yet/,
  ]);

  const ben = await answerAndLock(browser, code, "Ben");
  await expect(done.getByRole("listitem").filter({ hasText: "Ben" })).toHaveText(
    /^Ben\s*answered\s*not predicted yet/,
  );
  const ana = await answerAndLock(browser, code, "Ana");
  await ana.getByRole("button", { name: "Likely Tea" }).click();
  await lockWhenTired(ana, 1);
  await expect(done.getByRole("listitem").filter({ hasText: "Ana" })).toHaveText(
    /^Ana\s*answered\s*predicted/,
  );
  await expect(ben.getByRole("button", { name: /I'm tired/ })).toBeVisible();
  await lockWhenTired(ben, 2);

  await moveTo(page, "End session", "End session");
  await moveTo(page, "Reveal results", "Reveal to everyone");

  await expect(screen.getByRole("heading", { name: "Tea or coffee?" })).toBeVisible();
  await expect(screen.getByText("1 / 4")).toBeVisible();
  await expect(
    screen.getByRole("list", { name: "Tea or coffee?" }).getByRole("listitem"),
  ).toHaveText([/^Tea\s*2$/, /^Coffee\s*0$/]);
  await screen.keyboard.press("ArrowRight");
  await expect(screen.getByRole("heading", { name: "One box or two?" })).toBeVisible();
  await screen.getByRole("button", { name: "Next page" }).click();
  await expect(screen.getByRole("heading", { name: "Most predictable" })).toBeVisible();
  await expect(screen.getByText("Ben", { exact: true })).toBeVisible();
  await screen.keyboard.press("ArrowRight");
  const ranking = screen.getByRole("list", { name: "Ranking" });
  await expect(ranking.getByRole("listitem")).toHaveText([
    /^1\s*Ana\s*0\.29$/,
    /^2\s*Ben\s*0\.50$/,
  ]);
  await expect(ranking.getByRole("separator", { name: "“No idea” guess 0.50" })).toBeVisible();
  await screen.keyboard.press("ArrowLeft");
  await expect(screen.getByRole("heading", { name: "Most predictable" })).toBeVisible();
  await screen.keyboard.press("Alt+ArrowRight");
  await expect(screen.getByText("3 / 4")).toBeVisible();

  await moveTo(page, "Hide results", "Hide results");
  await expect(screen.getByRole("list", { name: "Who is done" })).toBeVisible();
});
