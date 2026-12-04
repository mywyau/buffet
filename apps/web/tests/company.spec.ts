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
  await page.getByRole("button", { name: "Apply these 4 inputs" }).click();
  await expect(
    page.getByRole("spinbutton", { name: "Operating margin", exact: true }),
  ).toHaveValue("18.571429");
  await expect(
    page.getByRole("spinbutton", {
      name: "Market price / share ($)",
      exact: true,
    }),
  ).toHaveValue("32");
  const useCash = page.getByRole("button", {
    name: "Use calculated excess cash",
  });
  await expect(useCash).toBeDisabled();
  await page
    .getByLabel("Cash needed to run the business ($ millions)")
    .fill("5");
  await useCash.click();
  await expect(page.getByLabel("Excess cash ($)", { exact: true })).toHaveValue(
    "25000000",
  );
  await expect(page.getByLabel("Debt ($)", { exact: true })).toHaveValue(
    "42000000",
  );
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

test("save, reopen and compare a frozen valuation", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Valuation", exact: true }).click();
  const name = "Fixture review " + Date.now();
  await page.getByLabel("Valuation name").fill(name);
  await page
    .getByRole("button", { name: "Save valuation", exact: true })
    .click();
  await expect(page.getByRole("heading", { name, exact: true })).toBeVisible();
  await page.reload();
  await page.getByRole("button", { name: "Valuation", exact: true }).click();
  await page.getByLabel("Open saved valuation").selectOption({
    label: name + " · " + new Date().toISOString().slice(0, 10),
  });
  const row = page
    .getByRole("table", { name: "Valuation comparison" })
    .getByRole("row", { name: /Base/ });
  await expect(row.getByRole("cell").first()).toHaveText("$36.07");
  await page
    .getByRole("button", { name: "Edit a copy using saved filings" })
    .click();
  await page.getByRole("spinbutton", { name: "WACC", exact: true }).fill("12");
  await expect(row.getByRole("cell").nth(1)).toHaveText(/^\$[\d,.]+$/);
  await expect(row.getByRole("cell").nth(2)).toHaveText(/^-\$/);
  await expect(row.getByRole("cell").first()).toHaveText("$36.07");
  await expect(
    page
      .getByRole("table", { name: "Assumption comparison" })
      .getByRole("row", { name: /WACC/ }),
  ).toContainText("changed");
});
