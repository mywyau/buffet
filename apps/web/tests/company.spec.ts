import { test, expect } from "@playwright/test";
test("inspect a reported value and reprice the same annual snapshot", async ({
  page,
}) => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Canopy Instruments" }),
  ).toBeVisible();
  await page.getByRole("button", { name: /Annual revenue/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText("280000000 USD");
  await expect(
    dialog.getByRole("link", { name: "Original response" }),
  ).toHaveAttribute("href", /\/api\/raw\/[a-f0-9]{64}/);
  await dialog.getByRole("button", { name: "Close" }).click();
  await page.getByRole("button", { name: "Statements", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Annual statements" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Valuation", exact: true }).click();
  const base = page
    .getByRole("button", { name: /Base case/ })
    .locator("strong");
  await expect(base).toBeVisible();
  const previous = await base.innerText();
  await page.getByRole("spinbutton", { name: "WACC", exact: true }).fill("12");
  await expect(base).toBeVisible();
  await expect(base).not.toHaveText(previous);
  await page.getByRole("spinbutton", { name: "WACC", exact: true }).fill("2");
  await expect(
    page.getByText(/WACC must exceed terminal growth/),
  ).toBeVisible();
  await page.getByRole("button", { name: "Sources", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Source ledger" }),
  ).toBeVisible();
});
