import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, test } from "vitest";
import { Session } from "../src/hub/session.js";
import { fakeHub, renderApp, settle, wireUser } from "./support.js";

afterEach(cleanup);

test("nobody signed in sees the login form", async () => {
  await renderApp({ user: null });
  expect(screen.getByLabelText("Username")).toBeTruthy();
  expect(screen.getByLabelText("Password")).toBeTruthy();
});

test("a fresh instance asks for its first account", async () => {
  await renderApp({ user: null, info: { setup_required: true } });
  expect(screen.getByRole("heading", { name: "Set up plsremind" })).toBeTruthy();
});

test("an instance that has a setup code asks for it with the first account", async () => {
  const app = await renderApp({
    user: null,
    info: { setup_required: true, setup_token_required: true },
  });
  app.route("POST", "/setup", { status: 403, body: { error: { code: "invalid_setup_token" } } });
  fireEvent.change(screen.getByLabelText("Setup code"), { target: { value: "s3cret" } });
  fireEvent.change(screen.getByLabelText("Username"), { target: { value: "root" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "a long password" } });
  fireEvent.click(screen.getByRole("button", { name: "Create account" }));
  await waitFor(() => expect(app.sent("POST", "/setup")).toHaveLength(1));
  expect(app.sent("POST", "/setup")[0]!.body).toMatchObject({
    setup_token: "s3cret",
    username: "root",
  });
  expect(
    await screen.findByText("The setup code is wrong. It is in PLSREMIND_SETUP_TOKEN."),
  ).toBeTruthy();
});

test("an instance without a setup code does not ask for one", async () => {
  await renderApp({ user: null, info: { setup_required: true } });
  expect(screen.queryByLabelText("Setup code")).toBeNull();
});

test("the sidebar shows the lists with their open items", async () => {
  await renderApp();
  const nav = screen.getByRole("navigation");
  expect(within(nav).getByRole("link", { name: /All items/ })).toBeTruthy();
  expect(within(nav).getByRole("link", { name: /Inbox/ }).textContent).toContain("2");
  expect(within(nav).getByRole("link", { name: /Work/ }).textContent).toContain("0");
  expect(within(nav).getByRole("link", { name: "Calendar" })).toBeTruthy();
  expect(within(nav).getByRole("link", { name: "Done" })).toBeTruthy();
  expect(within(nav).getByRole("link", { name: "Settings" })).toBeTruthy();
});

test("the sidebar shows the wordmark for either theme, whatever the instance is called", async () => {
  await renderApp({ info: { name: "Family" } });
  const nav = screen.getByRole("navigation");
  const marks = within(nav).getAllByRole("img", { name: "plsremind" });
  expect(marks.map((mark) => mark.getAttribute("src"))).toEqual([
    "/wordmark.svg",
    "/wordmark-dark.svg",
  ]);
  expect(within(nav).queryByText("Family")).toBeNull();
});

test("a lost connection is said quietly and the data stays", async () => {
  const app = await renderApp();
  expect(screen.queryByText(/Reconnecting/)).toBeNull();
  act(() => app.gateway.current.drop());
  expect(screen.getByText(/Reconnecting/)).toBeTruthy();
  expect(screen.getByRole("link", { name: /Inbox/ })).toBeTruthy();
  await waitFor(() => expect(app.gateway.sockets).toHaveLength(2), { timeout: 3000 });
  await act(async () => {
    const socket = await app.gateway.opened();
    socket.hello();
    socket.dispatch("RESUMED", {}, 3);
    await settle();
  });
  expect(screen.queryByText(/Reconnecting/)).toBeNull();
});

test("a session that ended leads to the login and remembers where one was", async () => {
  const app = await renderApp({ path: "/lists/l2" });
  app.setUser(null);
  await act(async () => {
    app.gateway.current.drop(4004, "session ended");
    await settle();
  });
  await waitFor(() => expect(screen.getByLabelText("Username")).toBeTruthy());
  expect(app.path()).toBe("/login?next=%2Flists%2Fl2");
});

test("a first connection that fails is tried again", async () => {
  const app = await renderApp({ hold: true });
  await act(async () => {
    (await app.gateway.opened()).drop();
    await settle();
  });
  expect(screen.getByText(/Connecting/)).toBeTruthy();
  await waitFor(() => expect(app.gateway.sockets).toHaveLength(2), { timeout: 4000 });
  await act(() => app.connect());
  expect(screen.getByRole("link", { name: /Inbox/ })).toBeTruthy();
});

test("a write refused for want of a login leads to the login", async () => {
  const app = await renderApp({
    path: "/lists/l2",
    user: wireUser({ locale: "en", timezone: "Pacific/Kiritimati" }),
  });
  app.route("PATCH", "/users/@me", { status: 401, body: { error: { code: "unauthorized" } } });
  app.setUser(null);
  fireEvent.click(screen.getByRole("button", { name: /^Use / }));
  await waitFor(() => expect(screen.getByLabelText("Username")).toBeTruthy());
  expect(app.path()).toBe("/login?next=%2Flists%2Fl2");
});

test("signing out on purpose does not remember the page for the next person", async () => {
  const app = await renderApp({ path: "/lists/l2" });
  app.route("POST", "/auth/logout", () => {
    app.setUser(null);
    return { status: 204 };
  });
  fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
  await waitFor(() => expect(screen.getByLabelText("Username")).toBeTruthy());
  expect(app.path()).toBe("/login");
});

test("a page wanted before signing in elsewhere opens after coming back", async () => {
  sessionStorage.setItem("plsremind.next", `${Date.now()} /lists/l2`);
  const app = await renderApp();
  await waitFor(() => expect(app.path()).toBe("/lists/l2"));
  expect(sessionStorage.getItem("plsremind.next")).toBeNull();
});

test("the profile's language and theme apply", async () => {
  await renderApp({ user: wireUser({ locale: "de", preferences: { theme: "dark" } }) });
  expect(screen.getByRole("link", { name: /Alle Einträge/ })).toBeTruthy();
  expect(document.documentElement.dataset.theme).toBe("dark");
  expect(document.documentElement.lang).toBe("de");
});

test("an address nobody knows says so", async () => {
  await renderApp({ path: "/nowhere" });
  expect(screen.getByRole("heading", { name: "Not found" })).toBeTruthy();
});

test("after signing out nothing of the account stays on the page, even if the hub then fails", async () => {
  const app = await renderApp();
  app.route("POST", "/auth/logout", () => {
    app.route("GET", "/info", {
      status: 500,
      body: { error: { code: "internal", message: "down" } },
    });
    return { status: 204 };
  });
  fireEvent.click(screen.getByRole("button", { name: "Sign out" }));
  await waitFor(() => expect(screen.queryByRole("link", { name: /Inbox/ })).toBeNull());
  expect(screen.queryByText("Call Mia")).toBeNull();
});

test("settings saved while the session starts over are not undone by what it fetched before", async () => {
  const hub = fakeHub({ info: { privacy_url: "" } });
  const session = new Session(hub.make);
  session.reload();
  await settle();
  await hub.connect();
  expect(session.state.phase).toBe("ready");
  session.reload();
  await settle();
  session.adopt({
    name: "Home",
    registration: "invite",
    privacyUrl: "https://example.com/privacy",
  });
  await hub.connect();
  expect(session.state.phase === "ready" && session.state.info).toMatchObject({
    name: "Home",
    registration: "invite",
    privacyUrl: "https://example.com/privacy",
  });
  session.stop();
});
