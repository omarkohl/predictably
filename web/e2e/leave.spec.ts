import { expect, test } from "@playwright/test";

import { answerAndLockOn, createTwoQuestionSession, logInAsAdmin, newPhone } from "./helpers";

test("people share one phone: each leaves it for the next and comes back with the PIN", async ({
  page,
  browser,
}) => {
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, `Shared ${String(Date.now())}`, ["Ana", "Ben"]);
  const phone = await newPhone(browser);
  await answerAndLockOn(phone, code, "Ana", ["Tea", "One box"]);
  const line = (await phone.getByText(/^You are Ana · PIN \d{4}$/).textContent()) ?? "";
  const pin = line.slice(-4);

  await phone.context().setOffline(true);
  await phone.getByRole("button", { name: "Likely Tea" }).click();
  await phone.getByRole("button", { name: "Leave this device" }).click();
  const dialog = phone.getByRole("dialog", { name: "Leave this device?" });
  await expect(dialog).toContainText(`Remember PIN ${pin} to come back`);
  await expect(dialog).toContainText("Your last change is not saved yet.");
  await expect(dialog.getByRole("button", { name: "Leave", exact: true })).toBeDisabled();
  await phone.context().setOffline(false);
  await dialog.getByRole("button", { name: "Leave", exact: true }).click();

  await expect(phone.getByRole("heading", { name: "Who are you?" })).toBeVisible();
  await expect(phone.getByRole("button", { name: "Ana" })).toContainText("taken");
  await phone.getByRole("button", { name: "Ben" }).click();
  await phone.getByRole("dialog").getByRole("button", { name: "Yes, I am Ben" }).click();
  await phone.getByRole("button", { name: "Got it" }).click();
  await expect(phone.getByText(/^Hi Ben!/)).toBeVisible();

  await phone.getByRole("button", { name: "Leave this device" }).click();
  await phone
    .getByRole("dialog", { name: "Leave this device?" })
    .getByRole("button", { name: "Leave", exact: true })
    .click();
  await phone.getByRole("button", { name: "Ana" }).click();
  const ask = phone.getByRole("dialog", { name: "Enter Ana’s PIN" });
  await ask.getByLabel("PIN").fill(pin);
  await ask.getByRole("button", { name: "Continue as Ana" }).click();
  await expect(phone.getByText(`You are Ana · PIN ${pin}`)).toBeVisible();
  await expect(phone.getByRole("heading", { name: "Ben", level: 2 })).toBeVisible();
});
