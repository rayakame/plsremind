import type { Locator } from "@playwright/test";
import { expect, openNav, test } from "./helpers.js";

/** Where the text itself starts, without the box's padding. */
function textLeft(locator: Locator): Promise<number> {
  return locator.evaluate((element) => {
    const range = document.createRange();
    range.selectNodeContents(element);
    return range.getBoundingClientRect().x;
  });
}

test("the name at the foot of the navigation sits level with signing out @core", async ({
  page,
  account,
}) => {
  const long = "A display name long enough that the navigation has to cut it short";
  for (const shown of [long.slice(0, 64), account.user.displayName, "ray"]) {
    await account.rest.updateUser({ displayName: shown });
    await page.goto("/");
    await openNav(page);
    const nav = page.getByRole("navigation", { name: "Main" });
    const name = nav.getByText(shown, { exact: true });
    const box = (await name.boundingBox())!;
    const out = (await nav.getByRole("button", { name: "Sign out" }).boundingBox())!;
    expect(Math.abs(box.y + box.height / 2 - (out.y + out.height / 2)), shown).toBeLessThanOrEqual(
      1,
    );
    const settings = nav.getByRole("link", { name: "Settings" }).locator(".t");
    expect(
      Math.abs((await textLeft(name)) - (await textLeft(settings))),
      shown,
    ).toBeLessThanOrEqual(1);
    await expect(name).toHaveAttribute("title", shown);
    const cut = await name.evaluate((element) => element.scrollWidth > element.clientWidth);
    if (shown.length === 64) expect(cut, shown).toBe(true);
    if (shown === "ray") expect(cut, shown).toBe(false);
  }
});
