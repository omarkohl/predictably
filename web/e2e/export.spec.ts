import { readFile } from "node:fs/promises";

import { expect, test } from "@playwright/test";

import { answerAndLock, createTwoQuestionSession, lockWhenTired, logInAsAdmin } from "./helpers";

test("the host downloads a session as JSON and as CSV", async ({ page, browser }) => {
  await logInAsAdmin(page);
  const title = `Export ${String(Date.now())}`;
  const code = await createTwoQuestionSession(page, title, ["Ana", "Ben"]);
  await answerAndLock(browser, code, "Ben");
  const ana = await answerAndLock(browser, code, "Ana");
  await ana.getByRole("button", { name: "Likely Tea" }).click();
  await lockWhenTired(ana, 1);

  const [json] = await Promise.all([
    page.waitForEvent("download"),
    page.getByRole("link", { name: "Download JSON" }).click(),
  ]);
  expect(json.suggestedFilename()).toBe(`predictably-${code}.json`);
  const data = JSON.parse(await readFile(await json.path(), "utf8")) as {
    title: string;
    persons: { name: string; answers: { option: string }[] }[];
  };
  expect(data.title).toBe(title);
  expect(data.persons.find((p) => p.name === "Ana")?.answers.map((a) => a.option)).toEqual([
    "Tea",
    "One box",
  ]);

  const [csv] = await Promise.all([
    page.waitForEvent("download"),
    page.getByRole("link", { name: "Download CSV" }).click(),
  ]);
  expect(csv.suggestedFilename()).toBe(`predictably-${code}.csv`);
  const lines = (await readFile(await csv.path(), "utf8")).split("\n");
  expect(lines[0]).toBe(
    "predictor,target,question,option,probability,set by predictor,real answer",
  );
  expect(lines[1]).toBe("Ana,Ben,Tea or coffee?,Tea,80,yes,yes");
});
