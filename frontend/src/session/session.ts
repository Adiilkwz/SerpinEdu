import createClient from "openapi-fetch";
import { api, type Schemas } from "@/api/client";
import { send, type Result } from "@/api/result";
import type { paths } from "@/api/schema";

export type User = Schemas["CurrentUser"];
export type Session = { status: "loading" } | { status: "guest" } | { status: "user"; user: User };

export const LOADING: Session = { status: "loading" };

let session: Session = LOADING;
// Kept only in memory, so it is renewed after a page reload (ADR-0009).
let accessToken: string | null = null;
let channel: BroadcastChannel | null = null;
let refreshing: Promise<RefreshResult> | null = null;
const listeners = new Set<() => void>();

type RefreshResult = "renewed" | "rejected" | "failed";

// API client for the current user: it sends the access token and renews an expired one.
export const userApi = createClient<paths>({ baseUrl: "/api/v1", fetch: fetchWithToken });

export function getSession(): Session {
  return session;
}

// Administrators do not enrol in courses, so they have no "My learning".
export function hasLearning(user: User): boolean {
  return user.role !== "administrator";
}

export function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

export function startSession() {
  if (channel !== null) {
    return;
  }
  // Another tab logged in, logged out or confirmed the email.
  channel = new BroadcastChannel("serpinedu-session");
  channel.onmessage = () => void restore();
  void restore();
}

export async function logIn(email: string, password: string): Promise<Result<User>> {
  const login = await send(api.POST("/auth/login", { body: { email, password } }));
  if (login.error) {
    return login;
  }
  accessToken = login.data.access_token;
  const user = await loadUser();
  if (!user.error) {
    tellOtherTabs();
  }
  return user;
}

export async function logOut(): Promise<Result<unknown>> {
  const result = await withRefreshToken(() => send(api.POST("/auth/logout")));
  if (result.error && result.error.code !== "invalid_refresh_token") {
    return result;
  }
  becomeGuest();
  tellOtherTabs();
  return { data: null };
}

export async function confirmEmail(token: string): Promise<Result<unknown>> {
  const result = await send(api.POST("/auth/confirm-email", { body: { token } }));
  if (!result.error) {
    if (session.status === "user") {
      await loadUser();
    }
    tellOtherTabs();
  }
  return result;
}

export async function loadUser(): Promise<Result<User>> {
  const result = await send(userApi.GET("/me"));
  if (!result.error) {
    setSession({ status: "user", user: result.data });
  }
  return result;
}

async function restore() {
  const result = await refresh();
  if (result === "rejected") {
    becomeGuest();
    return;
  }
  const loaded = result === "renewed" && !(await loadUser()).error;
  if (!loaded && session.status === "loading") {
    becomeGuest();
  }
}

function refresh(): Promise<RefreshResult> {
  refreshing ??= withRefreshToken(async (): Promise<RefreshResult> => {
    const result = await send(api.POST("/auth/refresh"));
    if (!result.error) {
      accessToken = result.data.access_token;
      return "renewed";
    }
    return result.error.code === "invalid_refresh_token" ? "rejected" : "failed";
  }).finally(() => {
    refreshing = null;
  });
  return refreshing;
}

// A refresh token works once, and all tabs share its cookie, so the tabs take turns.
// Browsers offer locks only on HTTPS and on localhost.
async function withRefreshToken<T>(action: () => Promise<T>): Promise<T> {
  return navigator.locks ? await navigator.locks.request("serpinedu-refresh-token", action) : action();
}

async function fetchWithToken(request: Request): Promise<Response> {
  const copy = request.clone();
  const usedToken = accessToken;
  const response = await fetch(authorize(request));
  if (response.status !== 401 || usedToken === null) {
    return response;
  }
  if (usedToken === accessToken) {
    const result = await refresh();
    if (result === "failed") {
      return response;
    }
    if (result === "rejected") {
      becomeGuest();
    }
  }
  return fetch(authorize(copy));
}

function authorize(request: Request): Request {
  if (accessToken !== null) {
    request.headers.set("Authorization", `Bearer ${accessToken}`);
  }
  return request;
}

function becomeGuest() {
  accessToken = null;
  setSession({ status: "guest" });
}

function setSession(next: Session) {
  session = next;
  listeners.forEach((listener) => listener());
}

function tellOtherTabs() {
  channel?.postMessage("changed");
}
