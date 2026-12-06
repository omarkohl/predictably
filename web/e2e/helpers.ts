import { expect, test, type Browser, type Page } from "@playwright/test";

export async function logInAsAdmin(page: Page) {
  await page.goto("/");
  await page.getByRole("link", { name: "Admin" }).click();
  await page.getByLabel("Password", { exact: true }).fill("e2e");
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page.getByRole("heading", { name: "Sessions" })).toBeVisible();
}

export async function newPhone(browser: Browser): Promise<Page> {
  const { viewport, isMobile, hasTouch, deviceScaleFactor, baseURL } = test.info().project.use;
  const context = await browser.newContext({
    ...(viewport === undefined ? {} : { viewport }),
    ...(isMobile === undefined ? {} : { isMobile }),
    ...(hasTouch === undefined ? {} : { hasTouch }),
    ...(deviceScaleFactor === undefined ? {} : { deviceScaleFactor }),
    ...(baseURL === undefined ? {} : { baseURL }),
  });
  return context.newPage();
}

export async function joinWithCode(page: Page, code: string) {
  await page.goto("/");
  await page.getByLabel("Session code").fill(code);
  await page.getByRole("button", { name: "Join" }).click();
}

export async function createTwoQuestionSession(
  page: Page,
  title: string,
  names: string[],
): Promise<string> {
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
  for (const name of names) {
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

export async function answerAndLock(
  browser: Browser,
  code: string,
  name: string,
  answers: readonly string[] = ["Tea", "One box"],
): Promise<Page> {
  const phone = await newPhone(browser);
  await answerAndLockOn(phone, code, name, answers);
  return phone;
}

export async function answerAndLockOn(
  phone: Page,
  code: string,
  name: string,
  answers: readonly string[],
) {
  await joinWithCode(phone, code);
  await phone.getByRole("button", { name }).click();
  await phone
    .getByRole("dialog")
    .getByRole("button", { name: `Yes, I am ${name}` })
    .click();
  await phone.getByRole("button", { name: "Got it" }).click();
  for (const answer of answers) {
    await phone.getByRole("radio", { name: answer }).check();
  }
  await phone.getByRole("button", { name: "Lock answers" }).click();
  await phone.getByRole("dialog").getByRole("button", { name: "Yes, lock my answers" }).click();
}

export async function lockWhenTired(phone: Page, left: number) {
  await phone
    .getByRole("button", { name: `I'm tired, lock now (${String(left)} left at default)` })
    .click();
  await phone
    .getByRole("dialog", { name: "Lock your predictions?" })
    .getByRole("button", { name: "Yes, lock my predictions" })
    .click();
  await expect(phone.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
}

export async function moveTo(page: Page, button: string, confirm: string) {
  await page.getByRole("button", { name: button }).click();
  await page.getByRole("dialog").getByRole("button", { name: confirm }).click();
}
