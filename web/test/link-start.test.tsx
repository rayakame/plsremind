import { act, cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { takeLinkOrigin } from "../src/pages/linked-origin.js";
import { renderApp } from "./support.js";

const left = vi.hoisted(() => vi.fn());
vi.mock("../src/shell/leave.js", () => ({ leave: left }));

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  left.mockClear();
});

test("a link started from outside the dashboard waits for a click, then goes to the provider and back to the apps", async () => {
  const app = await renderApp({
    path: "/link/discord",
    hold: true,
    info: {
      login_methods: [
        { key: "discord", type: "discord", name: "Discord", login: true, link: true },
      ],
    },
  });
  await act(() => app.connect());
  const start = "http://hub.test/api/v1/auth/oauth/discord/start?intent=link";
  const go = await screen.findByRole("link", { name: "Link Discord" });
  expect(screen.getByText("Link your Discord account to plsremind?")).toBeTruthy();
  expect(go.getAttribute("href")).toBe(start);
  expect(left).not.toHaveBeenCalled();
  expect(takeLinkOrigin()).toBeNull();

  go.addEventListener("click", (event) => event.preventDefault());
  fireEvent.click(go);
  expect(takeLinkOrigin()).toBe("/settings/apps");
});
