import type {
  ErrorResponse,
  LoginRequest,
  Session,
  SessionInput,
  SessionList,
  SessionSummary,
  StateChange,
} from "./types.gen";

export class NotLoggedInError extends Error {
  constructor() {
    super("Not logged in as admin.");
  }
}

export class RefusedError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

function unexpected(res: Response): Error {
  return new Error(`The server answered ${String(res.status)} to ${res.url}.`);
}

type Method = "GET" | "POST" | "PUT" | "DELETE";

async function call(method: Method, path: string, body?: unknown): Promise<Response> {
  return fetch(path, {
    method,
    credentials: "same-origin",
    ...(method === "GET"
      ? {}
      : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body ?? {}) }),
  });
}

async function admin(method: Method, path: string, body?: unknown): Promise<Response> {
  const res = await call(method, path, body);
  if (res.ok) {
    return res;
  }
  if (res.status === 401) {
    throw new NotLoggedInError();
  }
  if (res.status === 400 || res.status === 404 || res.status === 409) {
    const refusal = (await res.json()) as ErrorResponse;
    throw new RefusedError(refusal.error, res.status);
  }
  throw unexpected(res);
}

export async function logIn(password: string): Promise<"ok" | "wrong-password"> {
  const request: LoginRequest = { password };
  const res = await call("POST", "/api/login", request);
  if (res.ok) {
    return "ok";
  }
  if (res.status === 401) {
    return "wrong-password";
  }
  throw unexpected(res);
}

export async function logOut(): Promise<void> {
  const res = await call("POST", "/api/logout");
  if (!res.ok) {
    throw unexpected(res);
  }
}

export async function isLoggedInAsAdmin(): Promise<boolean> {
  const res = await call("GET", "/api/admin/session");
  if (res.ok) {
    return true;
  }
  if (res.status === 401) {
    return false;
  }
  throw unexpected(res);
}

function sessionPath(code: string): string {
  return `/api/admin/sessions/${encodeURIComponent(code)}`;
}

export async function listSessions(): Promise<SessionSummary[]> {
  const res = await admin("GET", "/api/admin/sessions");
  return ((await res.json()) as SessionList).sessions;
}

export async function getSession(code: string): Promise<Session> {
  const res = await admin("GET", sessionPath(code));
  return (await res.json()) as Session;
}

export async function createSession(input: SessionInput): Promise<Session> {
  const res = await admin("POST", "/api/admin/sessions", input);
  return (await res.json()) as Session;
}

export async function updateSession(code: string, input: SessionInput): Promise<Session> {
  const res = await admin("PUT", sessionPath(code), input);
  return (await res.json()) as Session;
}

export async function deleteSession(code: string): Promise<void> {
  await admin("DELETE", sessionPath(code));
}

export async function duplicateSession(code: string): Promise<Session> {
  const res = await admin("POST", `${sessionPath(code)}/duplicate`);
  return (await res.json()) as Session;
}

export async function changeState(code: string, from: string, state: string): Promise<Session> {
  const request: StateChange = { from, state };
  const res = await admin("POST", `${sessionPath(code)}/state`, request);
  return (await res.json()) as Session;
}
