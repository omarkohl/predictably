import { expect, test, type Browser, type Page } from "@playwright/test";

import { joinWithCode, logInAsAdmin, newPhone } from "./helpers";

async function createOpenSession(page: Page, title: string): Promise<string> {
  await page.goto("/admin");
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill(title);
  const q1 = page.getByRole("group", { name: "Question 1" });
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await q1.getByLabel("Option 1", { exact: true }).fill("Tea");
  await q1.getByLabel("Option 2", { exact: true }).fill("Coffee");
  await page.getByRole("button", { name: "Add question" }).click();
  const q2 = page.getByRole("group", { name: "Question 2" });
  await q2.getByLabel("Title", { exact: true }).fill("One box or two?");
  await q2.getByLabel("Option 1", { exact: true }).fill("One box");
  await q2.getByLabel("Option 2", { exact: true }).fill("Two boxes");
  for (const name of ["Ana", "Ben", "Cy", "Dee"]) {
    await page.getByLabel("Add a person").fill(name);
    await page.getByLabel("Add a person").press("Enter");
  }
  await page.getByRole("button", { name: "Create session" }).click();
  await page.getByRole("link", { name: title, exact: true }).click();
  await page.getByRole("button", { name: "Open session" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Open session" }).click();
  await expect(page.getByRole("region", { name: "Session state" })).toContainText("Open");
  const code = (await page.getByText(/^Code /).textContent()) ?? "";
  return code.replace("Code", "").trim();
}

async function answerAndLock(browser: Browser, code: string, name: string): Promise<Page> {
  const phone = await newPhone(browser);
  await joinWithCode(phone, code);
  await phone.getByRole("button", { name }).click();
  await phone
    .getByRole("dialog")
    .getByRole("button", { name: `Yes, I am ${name}` })
    .click();
  await phone.getByRole("radio", { name: "Tea" }).check();
  await phone.getByRole("radio", { name: "One box" }).check();
  await phone.getByRole("button", { name: "Lock answers" }).click();
  await phone.getByRole("dialog").getByRole("button", { name: "Yes, lock my answers" }).click();
  return phone;
}

test("a participant predicts person by person, keeps drafts through a reload, and locks", async ({
  page,
  browser,
}) => {
  await logInAsAdmin(page);
  const code = await createOpenSession(page, `Predict night ${String(Date.now())}`);
  await answerAndLock(browser, code, "Ben");
  await answerAndLock(browser, code, "Cy");
  const ana = await answerAndLock(browser, code, "Ana");

  const persons = ana.getByRole("navigation", { name: "Persons" }).getByRole("button");
  await expect(persons).toHaveCount(2);
  await expect(ana.getByRole("heading", { name: "Tea or coffee?" })).toBeVisible();
  const first = ((await ana.getByRole("heading", { level: 2 }).textContent()) ?? "").trim();
  const second = first === "Ben" ? "Cy" : "Ben";
  await expect(ana.getByText(`How did ${first} answer?`)).toBeVisible();

  const field = (name: string, option: string) =>
    ana.getByRole("spinbutton", { name: `${name} probability for ${option}` });
  await expect(field(first, "Tea")).toHaveValue("50");
  await field(first, "Tea").fill("70");
  await expect(field(first, "Coffee")).toHaveValue("30");
  await field(first, "Coffee").fill("40");
  await expect(ana.getByText("Probabilities must sum to 100%")).toBeVisible();
  const next = ana.getByRole("button", { name: `Next: ${second}` });
  await expect(next).toBeDisabled();
  await ana.getByRole("button", { name: "Normalize" }).click();
  await expect(field(first, "Tea")).toHaveValue("63.64");
  await expect(next).toBeEnabled();
  await expect(ana.getByText("Saved.")).toBeVisible();

  await ana.reload();
  await expect(ana.getByRole("heading", { level: 2, name: second })).toBeVisible();
  await ana.getByRole("button", { name: `${first}, changed` }).click();
  await expect(field(first, "Tea")).toHaveValue("63.64");
  await expect(field(first, "Coffee")).toHaveValue("36.36");

  await next.click();
  const slider = ana.getByRole("slider", { name: `${second} probability for Tea` });
  await slider.focus();
  await slider.press("ArrowLeft");
  await expect(field(second, "Coffee")).toHaveValue("51");
  await field(second, "Tea").fill("48,5");
  await expect(field(second, "Coffee")).toHaveValue("51.5");

  await ana.getByRole("button", { name: "Next question" }).click();
  await expect(ana.getByRole("heading", { name: "One box or two?" })).toBeVisible();
  await expect(ana.getByRole("heading", { level: 2, name: first })).toBeVisible();
  await ana.context().setOffline(true);
  await ana.getByRole("button", { name: "Likely One box" }).click();
  await expect(field(first, "One box")).toHaveValue("80");
  await expect(ana.getByText(/^No connection/)).toBeVisible();
  await ana.context().setOffline(false);
  await expect(ana.getByText("Saved.")).toBeVisible();

  await ana.getByRole("button", { name: "I'm tired, lock now (1 left at default)" }).click();
  const dialog = ana.getByRole("dialog", { name: "Lock your predictions?" });
  await expect(dialog).toContainText(
    "1 person did not answer yet. Your predictions about them will be missing.",
  );
  await dialog.getByRole("button", { name: "Yes, lock my predictions" }).click();
  await expect(ana.getByRole("heading", { name: "Predictions locked" })).toBeVisible();
  await ana.reload();
  await expect(ana.getByRole("heading", { name: "Predictions locked" })).toBeVisible();
});
