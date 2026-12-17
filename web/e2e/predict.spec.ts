import { expect, test } from "@playwright/test";

import { answerAndLock, createTwoQuestionSession, logInAsAdmin } from "./helpers";

test("a participant predicts everyone else person by person, keeps drafts through a reload, and locks", async ({
  page,
  browser,
}) => {
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, `Predict night ${String(Date.now())}`, [
    "Ana",
    "Ben",
    "Cy",
  ]);
  await answerAndLock(browser, code, "Ben");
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
  await dialog.getByRole("button", { name: "Yes, lock my predictions" }).click();
  await expect(ana.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
  await ana.reload();
  await expect(ana.getByRole("heading", { name: "Waiting for the reveal" })).toBeVisible();
});

test("a question tab opens the first person not predicted yet in that question", async ({
  page,
  browser,
}) => {
  await logInAsAdmin(page);
  const code = await createTwoQuestionSession(page, `Tab night ${String(Date.now())}`, [
    "Ana",
    "Ben",
    "Cy",
  ]);
  const ana = await answerAndLock(browser, code, "Ana");
  await expect(ana.getByRole("dialog", { name: "Lock your answers?" })).toBeHidden();
  const first = ((await ana.getByRole("heading", { level: 2 }).textContent()) ?? "").trim();
  const second = first === "Ben" ? "Cy" : "Ben";
  await ana.getByRole("button", { name: "Likely Tea" }).click();

  const tabs = ana.getByRole("navigation", { name: "Questions" });
  await tabs.getByRole("button", { name: "One box or two?" }).click();
  await expect(ana.getByRole("heading", { level: 2, name: first })).toBeVisible();
  await tabs.getByRole("button", { name: "Tea or coffee?" }).click();

  await expect(ana.getByRole("heading", { level: 2, name: second })).toBeVisible();
});
