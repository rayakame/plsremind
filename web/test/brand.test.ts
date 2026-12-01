// @vitest-environment node
import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, test } from "vitest";

const web = (path: string) => fileURLToPath(new URL(`../${path}`, import.meta.url));
const brand = (path: string) =>
  fileURLToPath(new URL(`../../brand/export/${path}`, import.meta.url));

// The dashboard serves copies; brand/ is where the logo is made.
const copies: Record<string, string> = {
  "favicon.svg": "icon.svg",
  "favicon-32.png": "favicon-32.png",
  "favicon-16.png": "favicon-16.png",
  "apple-touch-icon.png": "avatar-180.png",
  "wordmark.svg": "wordmark.svg",
  "wordmark-dark.svg": "wordmark-dark.svg",
};

test("the logo files in public match the exports in brand", () => {
  for (const [served, source] of Object.entries(copies)) {
    expect(readFileSync(web(`public/${served}`)), served).toEqual(readFileSync(brand(source)));
  }
});

test("the page links its icons", () => {
  const page = readFileSync(web("index.html"), "utf8");
  expect(page).toContain('<link rel="icon" href="/favicon.svg" type="image/svg+xml" />');
  expect(page).toContain(
    '<link rel="icon" href="/favicon-32.png" sizes="32x32" type="image/png" />',
  );
  expect(page).toContain(
    '<link rel="icon" href="/favicon-16.png" sizes="16x16" type="image/png" />',
  );
  expect(page).toContain('<link rel="apple-touch-icon" href="/apple-touch-icon.png" />');
});
