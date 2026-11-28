import type { LoginRequest } from "./types.gen";

function unexpected(res: Response): Error {
  return new Error(`The server answered ${String(res.status)} to ${res.url}.`);
}

async function call(method: "GET" | "POST", path: string, body?: unknown): Promise<Response> {
  return fetch(path, {
    method,
    credentials: "same-origin",
    ...(method === "GET"
      ? {}
      : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body ?? {}) }),
  });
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
