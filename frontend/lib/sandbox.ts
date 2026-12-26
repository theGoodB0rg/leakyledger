export const DEMO = { email: "you@leakyledger.lab", password: "password" };

const key = (t: string) => `ll_tok_${t}`;

export function getToken(t: string): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(key(t));
}
export function setToken(t: string, v: string) {
  if (typeof window !== "undefined") localStorage.setItem(key(t), v);
}
export function clearToken(t: string) {
  if (typeof window !== "undefined") localStorage.removeItem(key(t));
}
