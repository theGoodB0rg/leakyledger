// Typed-ish client for the LeakyLedger Go API.
// NEXT_PUBLIC_API_BASE picks the server: unset means a local API on :9090 (dev);
// "same-origin" means the origin that served this page (production, where the Go
// server fronts both the API and this site); anything else is used as the URL.
const rawBase = process.env.NEXT_PUBLIC_API_BASE;
export const API_BASE = !rawBase
  ? "http://localhost:9090"
  : rawBase === "same-origin"
    ? ""
    : rawBase.replace(/\/$/, "");

export type Resp<T = unknown> = { status: number; data: T };

type Opts = { method?: string; token?: string; body?: unknown };

async function req<T = unknown>(path: string, opts: Opts = {}): Promise<Resp<T>> {
  const { method = "GET", token, body } = opts;
  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (token) headers["Authorization"] = `Bearer ${token}`;
  let res: Response;
  try {
    res = await fetch(API_BASE + path, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    return { status: 0, data: { error: "network error" } as T };
  }
  const text = await res.text();
  let data: unknown = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { raw: text };
  }
  return { status: res.status, data: data as T };
}

export interface Challenge {
  id: string;
  title: string;
  category: string;
  difficulty: "easy" | "medium" | "hard";
  points: number;
  brief: string;
  where: string;
  hints: string[];
  flag: boolean;
  requires?: string[];
  solved: boolean;
  solved_at?: string;
  unlocked: boolean;
}
export interface Progress {
  mode: string;
  score: number;
  max_score: number;
  solved: number;
  total: number;
  challenges: Challenge[];
}
export interface Board {
  tenant: string;
  alias: string;
  mode: string;
  progress: Progress;
}
export interface Txn {
  ID: number;
  UserID: number;
  Kind: string;
  AmountKobo: number;
  Counterpart: string;
  Reference: string;
  Note: string;
  CreatedAt: string;
}
export interface LeaderRow {
  rank: number;
  alias: string;
  score: number;
  solved: number;
  you: boolean;
}

export const api = {
  newSandbox: () => req<{ tenant: string; base: string }>("/api/new", { method: "POST" }),

  login: (t: string, email: string, password: string) =>
    req<{ token: string; user_id: number; is_admin: boolean }>(`/t/${t}/api/login`, {
      method: "POST",
      body: { email, password },
    }),
  register: (t: string, body: unknown) =>
    req<{ token: string; user_id: number; is_admin: boolean }>(`/t/${t}/api/register`, {
      method: "POST",
      body,
    }),
  me: (t: string, token: string) => req(`/t/${t}/api/me`, { token }),
  wallet: (t: string, token: string) =>
    req<{ user_id: number; balance_kobo: number }>(`/t/${t}/api/wallet`, { token }),
  transactions: (t: string, token: string) =>
    req<{ transactions: Txn[] }>(`/t/${t}/api/transactions`, { token }),
  transaction: (t: string, token: string, id: number | string) =>
    req<Txn>(`/t/${t}/api/transactions/${id}`, { token }),
  search: (t: string, token: string, ref: string) =>
    req<{ transactions: Txn[] }>(`/t/${t}/api/search?ref=${encodeURIComponent(ref)}`, { token }),
  send: (t: string, token: string, to_email: string, amount_kobo: number, note = "") =>
    req(`/t/${t}/api/send`, { method: "POST", token, body: { to_email, amount_kobo, note } }),
  adminUsers: (t: string, token: string) =>
    req<{ users: Array<Record<string, unknown>> }>(`/t/${t}/api/admin/users`, { token }),
  lab: (t: string) => req<Record<string, unknown>>(`/t/${t}/api/_lab`),

  game: {
    board: (t: string) => req<Board>(`/t/${t}/api/game/challenges`),
    flag: (t: string, challenge: string, flag: string) =>
      req<{ solved: boolean }>(`/t/${t}/api/game/flag`, { method: "POST", body: { challenge, flag } }),
    leaderboard: (t: string) => req<{ leaderboard: LeaderRow[] }>(`/t/${t}/api/game/leaderboard`),
    mode: (t: string, mode: string) =>
      req<{ mode: string }>(`/t/${t}/api/game/mode`, { method: "POST", body: { mode } }),
    alias: (t: string, alias: string) =>
      req<{ alias: string }>(`/t/${t}/api/game/alias`, { method: "POST", body: { alias } }),
    reset: (t: string) => req(`/t/${t}/api/game/reset`, { method: "POST" }),
  },

  support: {
    list: (t: string, token: string) =>
      req<{ messages: Msg[] }>(`/t/${t}/api/support`, { token }),
    post: (t: string, token: string, body: string) =>
      req<{ messages: Msg[] }>(`/t/${t}/api/support`, { method: "POST", token, body: { body } }),
  },
  profile: {
    get: (t: string, token: string) =>
      req<{ display_name: string; avatar: string; email: string }>(`/t/${t}/api/profile`, { token }),
    set: (t: string, token: string, display_name: string, avatar: string) =>
      req<Record<string, unknown>>(`/t/${t}/api/profile`, {
        method: "POST",
        token,
        body: { display_name, avatar },
      }),
  },
  promo: (t: string, token: string, code: string) =>
    req<{ redeemed: boolean; times: number; balance_kobo: number }>(`/t/${t}/api/promo`, {
      method: "POST",
      token,
      body: { code },
    }),
};

export interface Msg {
  id: number;
  author: string;
  body: string;
  created_at: string;
}

export function naira(kobo: number): string {
  const neg = kobo < 0;
  const k = Math.abs(kobo);
  const whole = Math.floor(k / 100).toLocaleString("en-NG");
  return (neg ? "-" : "") + "₦" + whole + "." + String(k % 100).padStart(2, "0");
}
