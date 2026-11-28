import { expect, test, type Page } from "@playwright/test";

import { logInAsAdmin } from "./helpers";

// Tests share one server, and a retry finds the rows of the failed attempt.
function unique(title: string): string {
  return `${title} ${String(Date.now())}`;
}

function question(page: Page, n: number) {
  return page.getByRole("group", { name: `Question ${String(n)}` });
}

function sessionRow(page: Page, title: string) {
  return page
    .getByRole("listitem")
    .filter({ has: page.getByRole("link", { name: title, exact: true }) });
}

async function createSmallSession(page: Page, title: string) {
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill(title);
  const q1 = question(page, 1);
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await q1.getByLabel("Option 1", { exact: true }).fill("Tea");
  await q1.getByLabel("Option 2", { exact: true }).fill("Coffee");
  await page.getByLabel("Add a person").fill("Ana");
  await page.getByLabel("Add a person").press("Enter");
  await page.getByRole("button", { name: "Create session" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
}

test("the admin creates a session with questions, options and persons, and edits it", async ({
  page,
}) => {
  const title = unique("Newcomb night");
  await logInAsAdmin(page);
  await page.getByRole("link", { name: "New session" }).click();
  await expect(page.getByRole("heading", { name: "New session" })).toBeVisible();

  await page.getByLabel("Session title").fill(title);
  const q1 = question(page, 1);
  await q1.getByLabel("Title", { exact: true }).fill("One box or two?");
  await q1.getByRole("button", { name: "Add description" }).click();
  await q1.getByLabel("Description").fill("The *predictor* is almost never wrong.");
  await q1.getByLabel("Option 1", { exact: true }).fill("Two boxes");
  await q1.getByLabel("Option 1", { exact: true }).press("Enter");
  await expect(q1.getByLabel("Option 2", { exact: true })).toBeFocused();
  await page.keyboard.type("One box");
  await page.keyboard.press("Enter");
  await expect(q1.getByLabel("Option 3", { exact: true })).toBeFocused();
  await page.keyboard.type("Not sure");
  await q1.getByRole("button", { name: "Move option 2 up" }).click();
  await expect(q1.getByLabel("Option 1", { exact: true })).toHaveValue("One box");
  await expect(q1.getByRole("button", { name: "Move option 1 up" })).toBeDisabled();
  await q1.getByRole("button", { name: "Remove option 3" }).click();
  await expect(q1.getByLabel("Option 3", { exact: true })).toHaveCount(0);
  await expect(q1.getByRole("button", { name: "Remove option 2" })).toBeDisabled();

  await page.getByRole("button", { name: "Add question" }).click();
  const q2 = question(page, 2);
  await expect(q2.getByLabel("Title", { exact: true })).toBeFocused();
  await page.keyboard.type("Free will?");
  await q2.getByLabel("Option 1", { exact: true }).fill("Yes");
  await q2.getByLabel("Option 2", { exact: true }).fill("No");
  await q2.getByRole("button", { name: "Move question up" }).click();
  await expect(question(page, 1).getByLabel("Title", { exact: true })).toHaveValue("Free will?");

  const newPerson = page.getByLabel("Add a person");
  for (const name of ["Ana", "Ben", "Cleo"]) {
    await newPerson.fill(name);
    await newPerson.press("Enter");
  }
  await expect(newPerson).toBeFocused();
  await newPerson.fill("ana");
  await page.getByRole("button", { name: "Add", exact: true }).click();
  await expect(page.getByText("ana is already in the list.")).toBeVisible();
  await newPerson.fill("");
  await page.getByRole("button", { name: "Remove Ben" }).click();
  await expect(page.getByLabel("Person 2", { exact: true })).toHaveValue("Cleo");

  await page.getByRole("button", { name: "Create session" }).click();

  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
  const row = sessionRow(page, title);
  await expect(row.getByText("Draft")).toBeVisible();
  await expect(row.getByText("2 questions · 2 persons")).toBeVisible();

  await row.getByRole("link", { name: title }).click();
  await expect(page.getByRole("heading", { name: "Edit session" })).toBeVisible();
  await expect(question(page, 1).getByLabel("Title", { exact: true })).toHaveValue("Free will?");
  const saved = question(page, 2);
  await expect(saved.getByLabel("Description")).toHaveValue(
    "The *predictor* is almost never wrong.",
  );
  await expect(saved.getByLabel("Option 1", { exact: true })).toHaveValue("One box");
  await expect(saved.getByLabel("Option 2", { exact: true })).toHaveValue("Two boxes");
  await expect(page.getByLabel("Person 1", { exact: true })).toHaveValue("Ana");

  await page.getByLabel("Session title").fill(`${title}, take 2`);
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
  await expect(sessionRow(page, `${title}, take 2`)).toBeVisible();
});

test("the server's reason is shown when a session cannot be saved", async ({ page }) => {
  await logInAsAdmin(page);
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill("Duplicate options");
  const q1 = question(page, 1);
  await q1.getByLabel("Title", { exact: true }).fill("Same?");
  await q1.getByLabel("Option 1", { exact: true }).fill("Yes");
  await q1.getByLabel("Option 2", { exact: true }).fill("yes");

  await page.getByRole("button", { name: "Create session" }).click();

  await expect(page.getByRole("alert")).toHaveText('Question 1 has the option "yes" twice.');
});

test("removing a question with text asks first", async ({ page }) => {
  await logInAsAdmin(page);
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByRole("button", { name: "Add question" }).click();
  await question(page, 2).getByLabel("Title", { exact: true }).fill("Keep me?");

  await question(page, 2).getByRole("button", { name: "Remove question" }).click();
  await question(page, 2).getByRole("button", { name: "Keep" }).click();
  await expect(question(page, 2).getByLabel("Title", { exact: true })).toHaveValue("Keep me?");

  await question(page, 2).getByRole("button", { name: "Remove question" }).click();
  await question(page, 2).getByRole("button", { name: "Remove", exact: true }).click();
  await expect(question(page, 2)).toHaveCount(0);
  await expect(question(page, 1).getByRole("button", { name: "Remove question" })).toBeDisabled();
});

test("the admin duplicates a session and deletes one after confirming", async ({ page }) => {
  const title = unique("Coffee club");
  await logInAsAdmin(page);
  await createSmallSession(page, title);

  await sessionRow(page, title).getByRole("button", { name: "Duplicate" }).click();

  await expect(page.getByRole("heading", { name: "Edit session" })).toBeVisible();
  await expect(page.getByLabel("Session title")).toHaveValue(`${title} (copy)`);
  await expect(question(page, 1).getByLabel("Option 2", { exact: true })).toHaveValue("Coffee");
  await expect(page.getByLabel("Person 1", { exact: true })).toHaveValue("Ana");
  await page.getByRole("link", { name: "Sessions" }).click();
  await expect(sessionRow(page, `${title} (copy)`)).toBeVisible();

  await sessionRow(page, title).getByRole("button", { name: "Delete" }).click();
  const dialog = page.getByRole("dialog", { name: `Delete “${title}”?` });
  await expect(dialog).toBeVisible();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(dialog).toBeHidden();
  await expect(sessionRow(page, title)).toBeVisible();

  await sessionRow(page, title).getByRole("button", { name: "Delete" }).click();
  await dialog.getByRole("button", { name: "Delete session" }).click();

  await expect(sessionRow(page, title)).toHaveCount(0);
  await expect(sessionRow(page, `${title} (copy)`)).toBeVisible();
  await page.reload();
  await expect(sessionRow(page, `${title} (copy)`)).toBeVisible();
  await expect(sessionRow(page, title)).toHaveCount(0);
});
