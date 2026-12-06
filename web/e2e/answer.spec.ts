import { expect, test, type Page } from "@playwright/test";

import { joinWithCode, logInAsAdmin, newPhone } from "./helpers";

async function createOpenSession(page: Page, title: string): Promise<string> {
  await page.goto("/admin");
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill(title);
  const q1 = page.getByRole("group", { name: "Question 1" });
  await q1.getByLabel("Title", { exact: true }).fill("One box or two?");
  await q1.getByRole("button", { name: "Add description" }).click();
  await q1
    .getByLabel("Description")
    .fill(
      "Read [the rules](https://example.org/rules) first.\n\n<button>Evil</button> [Trap](javascript:alert(1))",
    );
  await q1.getByLabel("Option 1", { exact: true }).fill("One box");
  await q1.getByLabel("Option 2", { exact: true }).fill("Two boxes");
  await page.getByRole("button", { name: "Add question" }).click();
  const q2 = page.getByRole("group", { name: "Question 2" });
  await q2.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await q2.getByLabel("Option 1", { exact: true }).fill("Tea");
  await q2.getByLabel("Option 2", { exact: true }).fill("Coffee");
  await page.getByLabel("Add a person").fill("Ana");
  await page.getByLabel("Add a person").press("Enter");
  await page.getByRole("button", { name: "Create session" }).click();
  await page.getByRole("link", { name: title, exact: true }).click();
  await page.getByRole("button", { name: "Open session" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Open session" }).click();
  await expect(page.getByRole("region", { name: "Session state" })).toContainText("Open");
  const code = (await page.getByText(/^Code /).textContent()) ?? "";
  return code.replace("Code", "").trim();
}

test("a participant answers, keeps the draft through a reload and an outage, and locks", async ({
  page,
  browser,
}) => {
  const title = `Answer night ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createOpenSession(page, title);
  const phone = await newPhone(browser);
  await joinWithCode(phone, code);
  await phone.getByRole("button", { name: "Ana" }).click();
  await phone.getByRole("dialog").getByRole("button", { name: "Yes, I am Ana" }).click();
  await phone.getByRole("button", { name: "Got it" }).click();

  await expect(phone.getByRole("heading", { name: "Your answers" })).toBeVisible();
  const lock = phone.getByRole("button", { name: "Lock answers" });
  await expect(lock).toBeDisabled();
  await expect(phone.getByText("2 questions left.")).toBeVisible();

  const rules = phone.getByRole("link", { name: "the rules" });
  await expect(rules).toBeHidden();
  await phone.getByText("Details").click();
  await expect(rules).toBeVisible();
  await expect(phone.getByRole("button", { name: "Evil" })).toHaveCount(0);
  await expect(phone.getByText("Trap", { exact: true })).not.toHaveAttribute("href", /javascript/i);

  await phone.getByRole("radio", { name: "Two boxes" }).check();
  await expect(phone.getByText("1 question left. Your choices are saved.")).toBeVisible();
  await phone.reload();
  await expect(phone.getByRole("radio", { name: "Two boxes" })).toBeChecked();

  await phone.context().setOffline(true);
  await phone.getByRole("radio", { name: "Coffee" }).check();
  await expect(phone.getByText(/^No connection/)).toBeVisible();
  await phone.context().setOffline(false);
  await expect(phone.getByText("Your choices are saved.")).toBeVisible();

  await lock.click();
  const dialog = phone.getByRole("dialog", { name: "Lock your answers?" });
  await expect(dialog).toContainText("This is final");
  await expect(dialog).toContainText("Two boxes");
  await expect(dialog).toContainText("Coffee");
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await phone.getByRole("radio", { name: "One box" }).check();
  await expect(phone.getByText("Your choices are saved.")).toBeVisible();

  await lock.click();
  await dialog.getByRole("button", { name: "Yes, lock my answers" }).click();
  await expect(phone.getByRole("heading", { name: "Answers locked" })).toBeVisible();
  await phone.reload();
  await expect(phone.getByRole("heading", { name: "Answers locked" })).toBeVisible();
  const mine = phone.getByRole("region", { name: "Your answers" });
  await expect(mine).toContainText("One box");
  await expect(mine).toContainText("Coffee");
  await expect(phone.getByRole("radio")).toHaveCount(0);
});
