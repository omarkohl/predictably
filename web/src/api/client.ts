import type {
  AdminOverview,
  Answer,
  ErrorResponse,
  JoinRequest,
  LockAnswersRequest,
  LockPredictionsRequest,
  LoginRequest,
  ParticipantSession,
  PersonResults,
  PersonValues,
  Prediction,
  PredictionDraft,
  ReleaseRequest,
  Results,
  Screen,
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

async function call(
  method: Method,
  path: string,
  body?: unknown,
  keepalive = false,
): Promise<Response> {
  return fetch(path, {
    method,
    credentials: "same-origin",
    keepalive,
    ...(method === "GET"
      ? {}
      : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(body ?? {}) }),
  });
}

async function refusal(res: Response): Promise<RefusedError> {
  const body = (await res.json()) as ErrorResponse;
  return new RefusedError(body.error, res.status);
}

async function participant(
  method: Method,
  path: string,
  body?: unknown,
  keepalive = false,
): Promise<Response> {
  const res = await call(method, path, body, keepalive);
  if (res.ok) {
    return res;
  }
  if ([400, 401, 403, 404, 409, 429].includes(res.status)) {
    throw await refusal(res);
  }
  throw unexpected(res);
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
    throw await refusal(res);
  }
  throw unexpected(res);
}

export async function logIn(password: string): Promise<"ok" | "wrong-password" | "too-many"> {
  const request: LoginRequest = { password };
  const res = await call("POST", "/api/login", request);
  if (res.ok) {
    return "ok";
  }
  if (res.status === 401) {
    return "wrong-password";
  }
  if (res.status === 429) {
    return "too-many";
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

export function exportUrl(code: string, format: "json" | "csv"): string {
  return `${sessionPath(code)}/export.${format}`;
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

export async function releaseName(code: string, personId: number): Promise<Session> {
  const request: ReleaseRequest = { personId };
  const res = await admin("POST", `${sessionPath(code)}/release`, request);
  return (await res.json()) as Session;
}

export async function getOverview(code: string): Promise<AdminOverview> {
  const res = await admin("GET", `${sessionPath(code)}/overview`);
  return (await res.json()) as AdminOverview;
}

export async function getPersonValues(code: string, personId: number): Promise<PersonValues> {
  const res = await admin("GET", `${sessionPath(code)}/persons/${String(personId)}/values`);
  return (await res.json()) as PersonValues;
}

export async function getAdminResults(code: string): Promise<Results> {
  const res = await admin("GET", `${sessionPath(code)}/results`);
  return (await res.json()) as Results;
}

export async function getAdminPersonResults(
  code: string,
  personId: number,
): Promise<PersonResults> {
  const res = await admin("GET", `${sessionPath(code)}/results/persons/${String(personId)}`);
  return (await res.json()) as PersonResults;
}

function publicPath(code: string): string {
  return `/api/sessions/${encodeURIComponent(code)}`;
}

export async function viewSession(code: string): Promise<ParticipantSession> {
  const res = await participant("GET", publicPath(code));
  return (await res.json()) as ParticipantSession;
}

export async function getScreen(code: string): Promise<Screen> {
  const res = await participant("GET", `${publicPath(code)}/screen`);
  return (await res.json()) as Screen;
}

export async function getResults(code: string, as = 0): Promise<Results> {
  const query = as === 0 ? "" : `?as=${String(as)}`;
  const res = await participant("GET", `${publicPath(code)}/results${query}`);
  return (await res.json()) as Results;
}

export async function getPersonResults(code: string, personId: number): Promise<PersonResults> {
  const res = await participant("GET", `${publicPath(code)}/results/persons/${String(personId)}`);
  return (await res.json()) as PersonResults;
}

export async function joinSession(
  code: string,
  personId: number,
  personal = "",
): Promise<ParticipantSession> {
  const request: JoinRequest = { personId, ...(personal === "" ? {} : { code: personal }) };
  const res = await participant("POST", `${publicPath(code)}/join`, request);
  return (await res.json()) as ParticipantSession;
}

export async function leaveSession(code: string): Promise<ParticipantSession> {
  const res = await participant("POST", `${publicPath(code)}/leave`, {});
  return (await res.json()) as ParticipantSession;
}

export async function saveAnswer(code: string, answer: Answer): Promise<void> {
  await participant("POST", `${publicPath(code)}/answer`, answer);
}

export async function lockAnswers(code: string, answers: Answer[]): Promise<ParticipantSession> {
  const request: LockAnswersRequest = { answers };
  const res = await participant("POST", `${publicPath(code)}/lock-answers`, request);
  return (await res.json()) as ParticipantSession;
}

export async function savePrediction(code: string, draft: PredictionDraft): Promise<void> {
  // keepalive lets the flush on page hide land after the tab closes.
  await participant("POST", `${publicPath(code)}/prediction`, draft, true);
}

export async function lockPredictions(
  code: string,
  predictions: Prediction[],
): Promise<ParticipantSession> {
  const request: LockPredictionsRequest = { predictions };
  const res = await participant("POST", `${publicPath(code)}/lock-predictions`, request);
  return (await res.json()) as ParticipantSession;
}
