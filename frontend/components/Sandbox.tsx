"use client";

import { AnimatePresence, motion } from "motion/react";
import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import { api, type Board } from "@/lib/api";
import { DEMO, getToken, setToken, clearToken } from "@/lib/sandbox";

type Toast = { id: number; msg: string; kind: "solve" | "info" | "error"; points?: number };

type Ctx = {
  tenant: string;
  token: string | null;
  board: Board | null;
  busy: boolean;
  login: (email?: string, password?: string) => Promise<boolean>;
  setTokenRaw: (t: string) => void;
  logout: () => void;
  refresh: () => Promise<void>;
  toast: (msg: string, kind?: Toast["kind"]) => void;
};

const SandboxCtx = createContext<Ctx | null>(null);
export const useSandbox = () => {
  const c = useContext(SandboxCtx);
  if (!c) throw new Error("useSandbox outside provider");
  return c;
};

export function SandboxProvider({ tenant, children }: { tenant: string; children: React.ReactNode }) {
  const [token, setTokenState] = useState<string | null>(null);
  const [board, setBoard] = useState<Board | null>(null);
  const [busy, setBusy] = useState(false);
  const [toasts, setToasts] = useState<Toast[]>([]);
  const solvedRef = useRef<Set<string>>(new Set());
  const nextId = useRef(1);

  const toast = useCallback((msg: string, kind: Toast["kind"] = "info", points?: number) => {
    const id = nextId.current++;
    setToasts((t) => [...t, { id, msg, kind, points }]);
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 4200);
  }, []);

  const refresh = useCallback(async () => {
    const { data } = await api.game.board(tenant);
    if (!data?.progress) return;
    // detect newly solved challenges and celebrate
    const solvedNow = new Set<string>();
    for (const c of data.progress.challenges) if (c.solved) solvedNow.add(c.id);
    if (solvedRef.current.size > 0) {
      for (const c of data.progress.challenges) {
        if (c.solved && !solvedRef.current.has(c.id)) {
          toast(`Solved: ${c.title}`, "solve", c.points);
        }
      }
    }
    solvedRef.current = solvedNow;
    setBoard(data);
  }, [tenant, toast]);

  const login = useCallback(
    async (email = DEMO.email, password = DEMO.password) => {
      setBusy(true);
      const { data } = await api.login(tenant, email, password);
      setBusy(false);
      if (data?.token) {
        setToken(tenant, data.token);
        setTokenState(data.token);
        return true;
      }
      return false;
    },
    [tenant],
  );

  const setTokenRaw = useCallback(
    (t: string) => {
      setToken(tenant, t);
      setTokenState(t);
    },
    [tenant],
  );

  const logout = useCallback(() => {
    clearToken(tenant);
    setTokenState(null);
  }, [tenant]);

  // on mount: restore token or auto-login as the demo user, then load the board
  useEffect(() => {
    const existing = getToken(tenant);
    (async () => {
      // A saved token can outlive its account (it expires after a day, and a
      // sandbox reset re-creates the users), so check it before trusting it.
      let ok = false;
      if (existing) {
        const me = await api.me(tenant, existing);
        ok = me.status === 200 && (me.data as { known?: boolean } | null)?.known !== false;
      }
      if (ok && existing) setTokenState(existing);
      else await login();
      await refresh();
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tenant]);

  return (
    <SandboxCtx.Provider value={{ tenant, token, board, busy, login, setTokenRaw, logout, refresh, toast }}>
      {children}
      <Toasts toasts={toasts} />
    </SandboxCtx.Provider>
  );
}

function Toasts({ toasts }: { toasts: Toast[] }) {
  return (
    <div className="pointer-events-none fixed bottom-5 right-5 z-50 flex w-80 flex-col gap-2">
      <AnimatePresence>
        {toasts.map((t) => (
          <motion.div
            key={t.id}
            initial={{ opacity: 0, x: 40, scale: 0.96 }}
            animate={{ opacity: 1, x: 0, scale: 1 }}
            exit={{ opacity: 0, x: 40 }}
            transition={{ type: "spring", stiffness: 320, damping: 26 }}
            className={`card px-4 py-3 text-sm shadow-xl ${
              t.kind === "solve"
                ? "border-flag/60"
                : t.kind === "error"
                  ? "border-bad/60"
                  : "border-line"
            }`}
          >
            {t.kind === "solve" ? (
              <div className="flex items-center justify-between gap-3">
                <span className="font-semibold text-flag">🏁 {t.msg}</span>
                {t.points ? <span className="font-bold text-accent">+{t.points}</span> : null}
              </div>
            ) : (
              <span className={t.kind === "error" ? "text-bad" : "text-ink"}>{t.msg}</span>
            )}
          </motion.div>
        ))}
      </AnimatePresence>
    </div>
  );
}
