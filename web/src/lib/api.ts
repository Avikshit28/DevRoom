// API client for the Go backend.
//
// The access token is held in a module variable, never in localStorage: a
// script that can read localStorage can steal a token from it, and the token
// only needs to live as long as the tab. The refresh token is an HttpOnly
// cookie, so JavaScript cannot read it at all — the browser just sends it to
// /api/auth/refresh.

export type User = {
  id: string;
  email: string;
  name: string;
  avatar_url: string;
  created_at: string;
};

export type Role = "interviewer" | "candidate" | "observer";
export type SessionStatus = "scheduled" | "live" | "ended";

export type Room = {
  id: string;
  title: string;
  language: string;
  created_at: string;
  role?: Role;
  status?: SessionStatus;
  scheduled_at?: string | null;
};

let accessToken: string | null = null;
let expiresAt = 0;

export function clearToken() {
  accessToken = null;
  expiresAt = 0;
}

/** HttpError carries the status so callers can tell 404 from 500. */
export class HttpError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

/**
 * Exchanges the refresh cookie for an access token. The server rotates the
 * cookie on every call, so this must not be run twice concurrently — a second
 * call would present the spent token and trip reuse detection, revoking every
 * session. The in-flight promise is shared to prevent that.
 */
let refreshInFlight: Promise<string> | null = null;

export function refresh(): Promise<string> {
  if (refreshInFlight) return refreshInFlight;

  refreshInFlight = (async () => {
    const res = await fetch("/api/auth/refresh", {
      method: "POST",
      credentials: "same-origin",
    });
    if (!res.ok) {
      clearToken();
      throw new HttpError(res.status, "not signed in");
    }
    const body = (await res.json()) as { access_token: string; expires_in: number };
    accessToken = body.access_token;
    // Renew a little early so a request never travels with a dead token.
    expiresAt = Date.now() + (body.expires_in - 30) * 1000;
    return body.access_token;
  })().finally(() => {
    refreshInFlight = null;
  });

  return refreshInFlight;
}

async function token(): Promise<string> {
  if (accessToken && Date.now() < expiresAt) return accessToken;
  return refresh();
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const send = async (bearer: string) =>
    fetch(path, {
      ...init,
      credentials: "same-origin",
      headers: {
        ...(init.body ? { "Content-Type": "application/json" } : {}),
        ...init.headers,
        Authorization: `Bearer ${bearer}`,
      },
    });

  let res = await send(await token());

  // One retry: the token may have expired between the check and the request.
  if (res.status === 401) {
    clearToken();
    res = await send(await refresh());
  }

  if (!res.ok) {
    throw new HttpError(res.status, await errorText(res));
  }
  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}

async function errorText(res: Response): Promise<string> {
  const body = (await res.text()).trim();
  if (body && body.length < 200) return body;
  return `request failed (${res.status})`;
}

export const api = {
  me: () => request<{ user: User }>("/api/me").then((r) => r.user),

  logout: async () => {
    await fetch("/api/auth/logout", { method: "POST", credentials: "same-origin" });
    clearToken();
  },

  listRooms: () => request<{ rooms: Room[] }>("/api/rooms").then((r) => r.rooms ?? []),

  getRoom: (id: string) => request<{ room: Room }>(`/api/rooms/${id}`).then((r) => r.room),

  createRoom: (title: string, language: string) =>
    request<{ room: Room }>("/api/rooms", {
      method: "POST",
      body: JSON.stringify({ title, language }),
    }).then((r) => r.room),

  createInvite: (roomId: string, role: Exclude<Role, "interviewer">) =>
    request<{ url: string; expires_at: string }>(`/api/rooms/${roomId}/invites`, {
      method: "POST",
      body: JSON.stringify({ role }),
    }),

  acceptInvite: (inviteToken: string) =>
    request<{ room_id: string; role: Role }>(`/api/invites/${inviteToken}/accept`, {
      method: "POST",
    }),
};

export const loginURL = (provider: "github" | "google") => `/api/auth/${provider}/login`;
