import { expect, test, type Page } from "@playwright/test";

import { logInAsAdmin } from "./helpers";

function sessionRow(page: Page, title: string) {
  return page
    .getByRole("listitem")
    .filter({ has: page.getByRole("link", { name: title, exact: true }) });
}

async function createSession(page: Page, title: string) {
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill(title);
  const q1 = page.getByRole("group", { name: "Question 1" });
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffe?");
  await q1.getByLabel("Option 1", { exact: true }).fill("Tea");
  await q1.getByLabel("Option 2", { exact: true }).fill("Coffee");
  for (const name of ["Ana", "Ben"]) {
    await page.getByLabel("Add a person").fill(name);
    await page.getByLabel("Add a person").press("Enter");
  }
  await page.getByRole("button", { name: "Create session" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
}

async function moveTo(page: Page, button: string, dialogTitle: string, confirm: string) {
  await page.getByRole("button", { name: button }).click();
  const dialog = page.getByRole("dialog", { name: dialogTitle });
  await expect(dialog).toBeVisible();
  await dialog.getByRole("button", { name: confirm }).click();
  await expect(dialog).toBeHidden();
}

function state(page: Page) {
  return page.getByRole("region", { name: "Session state" });
}

test("the admin opens a session, fixes a typo, changes persons, ends, reveals and goes back", async ({
  page,
}) => {
  const title = `Tea club ${String(Date.now())}`;
  await logInAsAdmin(page);
  await createSession(page, title);
  await sessionRow(page, title).getByRole("link", { name: title }).click();
  await expect(state(page)).toContainText("Draft");
  await expect(state(page)).toContainText("not open yet");

  await moveTo(page, "Open session", `Open “${title}”?`, "Open session");

  await expect(state(page)).toContainText("Open");
  await expect(state(page)).toContainText("can join");
  await expect(page.getByRole("button", { name: "Add question" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Add option" })).toHaveCount(0);
  await expect(page.getByText("Duplicate the session")).toBeVisible();
  const q1 = page.getByRole("group", { name: "Question 1" });
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await expect(page.getByRole("button", { name: "End session" })).toBeDisabled();
  await expect(state(page)).toContainText("Save your changes first");
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffe?");
  await page.getByLabel("Add a person").fill("Cleo");
  await expect(page.getByRole("button", { name: "End session" })).toBeDisabled();
  await page.getByLabel("Add a person").press("Enter");
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await page.getByRole("button", { name: "Remove Ana" }).click();
  const removal = page.getByRole("dialog", { name: "Remove Ana?" });
  await expect(removal).toContainText("predictions about Ana");
  await removal.getByRole("button", { name: "Remove Ana" }).click();
  await expect(page.getByLabel("Person 1", { exact: true })).toHaveValue("Ben");
  await page.getByRole("button", { name: "Save changes" }).click();

  const row = sessionRow(page, title);
  await expect(row.getByText("Open", { exact: true })).toBeVisible();
  await expect(row.getByText("1 question · 2 persons")).toBeVisible();
  await row.getByRole("link", { name: title }).click();
  await expect(
    page.getByRole("group", { name: "Question 1" }).getByLabel("Title", { exact: true }),
  ).toHaveValue("Tea or coffee?");

  await moveTo(page, "End session", `End “${title}”?`, "End session");
  await expect(state(page)).toContainText("Ended");
  await expect(page.getByLabel("Session title")).toBeHidden();
  await page.getByText("Show questions and persons").click();
  await expect(page.getByLabel("Session title")).toBeDisabled();
  await expect(page.getByRole("button", { name: "Save changes" })).toHaveCount(0);

  await moveTo(page, "Reveal results", `Reveal the results of “${title}”?`, "Reveal to everyone");
  await expect(state(page)).toContainText("Revealed");

  await page.getByRole("button", { name: "Hide results" }).click();
  const hide = page.getByRole("dialog", { name: "Hide the results again?" });
  await hide.getByRole("button", { name: "Cancel" }).click();
  await expect(state(page)).toContainText("Revealed");
  await moveTo(page, "Hide results", "Hide the results again?", "Hide results");
  await expect(state(page)).toContainText("Ended");

  await moveTo(page, "Reopen session", `Reopen “${title}”?`, "Reopen session");
  await expect(state(page)).toContainText("Open");
  await page.reload();
  await expect(state(page)).toContainText("Open");
});
