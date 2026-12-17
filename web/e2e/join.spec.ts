import { expect, test, type Page } from "@playwright/test";

import { joinWithCode, logInAsAdmin, newPhone } from "./helpers";

async function createSession(page: Page, title: string, open: boolean): Promise<string> {
  await page.goto("/admin");
  await page.getByRole("link", { name: "New session" }).click();
  await page.getByLabel("Session title").fill(title);
  const q1 = page.getByRole("group", { name: "Question 1" });
  await q1.getByLabel("Title", { exact: true }).fill("Tea or coffee?");
  await q1.getByLabel("Option 1", { exact: true }).fill("Tea");
  await q1.getByLabel("Option 2", { exact: true }).fill("Coffee");
  for (const name of ["Ana", "Ben"]) {
    await page.getByLabel("Add a person").fill(name);
    await page.getByLabel("Add a person").press("Enter");
  }
  await page.getByRole("button", { name: "Create session" }).click();
  await page.getByRole("link", { name: title, exact: true }).click();
  if (open) {
    await page.getByRole("button", { name: "Open session" }).click();
    await page.getByRole("dialog").getByRole("button", { name: "Open session" }).click();
    await expect(page.getByRole("region", { name: "Session state" })).toContainText("Open");
  }
  const code = (await page.getByText(/^Code /).textContent()) ?? "";
  return code.replace("Code", "").trim();
}

test("participants choose their names on their own phones, and the admin releases one", async ({
  page,
  browser,
}) => {
  const title = `Tea club ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createSession(page, title, true);

  const first = await newPhone(browser);
  await joinWithCode(first, code);
  await expect(first.getByRole("heading", { name: title })).toBeVisible();
  await expect(
    first.getByText("After the reveal, all answers and predictions are visible to the group."),
  ).toBeVisible();
  await first.getByRole("button", { name: "Ana" }).click();
  await first
    .getByRole("dialog", { name: "Are you Ana?" })
    .getByRole("button", { name: "Yes, I am Ana" })
    .click();
  await expect(first.getByRole("heading", { name: "Remember your code" })).toBeVisible();
  const personal = ((await first.getByText(/^\d{4}$/).textContent()) ?? "").trim();
  await first.getByRole("button", { name: "Got it" }).click();
  await expect(first.getByText(/^Hi Ana!/)).toBeVisible();
  await expect(first.getByText(`You are Ana · code ${personal}`)).toBeVisible();
  await first.reload();
  await expect(first.getByText(/^Hi Ana!/)).toBeVisible();

  const second = await newPhone(browser);
  await joinWithCode(second, code.toUpperCase());
  await expect(second.getByRole("button", { name: "Ana" })).toContainText("taken");
  await second.getByRole("button", { name: "Ana" }).click();
  const ask = second.getByRole("dialog", { name: "Enter Ana’s code" });
  await ask.getByLabel("Code").fill(personal === "0000" ? "1111" : "0000");
  await ask.getByRole("button", { name: "Continue as Ana" }).click();
  await expect(ask.getByRole("alert")).toHaveText("This code is wrong.");
  await ask.getByLabel("Code").fill(personal);
  await ask.getByRole("button", { name: "Continue as Ana" }).click();
  await expect(second.getByText(/^Hi Ana!/)).toBeVisible();
  await expect(second.getByText(`You are Ana · code ${personal}`)).toBeVisible();
  await first.reload();
  await expect(first.getByRole("heading", { name: "Who are you?" })).toBeVisible();

  await page.reload();
  await page.getByRole("button", { name: "Show the code of Ana" }).click();
  await expect(page.getByText(`Personal code ${personal}`)).toBeVisible();
  await page.getByRole("button", { name: "Release Ana’s name" }).click();
  await page
    .getByRole("dialog", { name: "Release Ana’s name?" })
    .getByRole("button", { name: "Release name" })
    .click();
  await expect(page.getByRole("button", { name: "Release Ana’s name" })).toHaveCount(0);

  await expect(first.getByRole("button", { name: "Ana" })).not.toContainText("taken");
  await first.getByRole("button", { name: "Ana" }).click();
  await first.getByRole("dialog").getByRole("button", { name: "Yes, I am Ana" }).click();
  await expect(first.getByRole("heading", { name: "Remember your code" })).toBeVisible();
  await first.getByRole("button", { name: "Got it" }).click();
  await expect(first.getByText(/^Hi Ana!/)).toBeVisible();

  await second.reload();
  await expect(second.getByRole("heading", { name: "Who are you?" })).toBeVisible();
});

test("the code can be typed right away on the home page", async ({ browser }) => {
  const phone = await newPhone(browser);
  await phone.goto("/");

  await phone.keyboard.type("22222");
  await phone.keyboard.press("Enter");

  await expect(phone.getByRole("heading", { name: "Session not found" })).toBeVisible();
});

test("a wrong code shows not found and a draft shows not open yet", async ({ page, browser }) => {
  const title = `Later ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createSession(page, title, false);
  const phone = await newPhone(browser);

  await joinWithCode(phone, "22222");
  await expect(phone.getByRole("heading", { name: "Session not found" })).toBeVisible();
  await phone.getByRole("link", { name: "Enter another code" }).click();

  await phone.getByLabel("Session code").fill(code);
  await phone.getByRole("button", { name: "Join" }).click();
  await expect(phone.getByRole("heading", { name: "Not open yet" })).toBeVisible();
  await expect(phone.getByText(title)).toBeVisible();

  await page.getByRole("button", { name: "Open session" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Open session" }).click();
  await expect(phone.getByRole("heading", { name: "Who are you?" })).toBeVisible();
});

test("a short network outage keeps the welcome screen and the open question", async ({
  page,
  browser,
}) => {
  const title = `Patchy wifi ${String(Date.now())}`;
  await logInAsAdmin(page);
  const code = await createSession(page, title, true);
  const phone = await newPhone(browser);
  await joinWithCode(phone, code);
  await phone.getByRole("button", { name: "Ben" }).click();
  const dialog = phone.getByRole("dialog", { name: "Are you Ben?" });
  await expect(dialog).toBeVisible();

  await phone.context().setOffline(true);
  await phone.waitForTimeout(4000);
  await expect(dialog).toBeVisible();
  await expect(phone.getByText("Could not reach the server")).toHaveCount(0);
  await phone.context().setOffline(false);

  await dialog.getByRole("button", { name: "Yes, I am Ben" }).click();
  await phone.getByRole("button", { name: "Got it" }).click();
  await expect(phone.getByText(/^Hi Ben!/)).toBeVisible();
});
