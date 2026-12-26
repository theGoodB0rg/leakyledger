"use client";

import { motion } from "motion/react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { api } from "@/lib/api";
import { useSandbox } from "./Sandbox";

const tabs = [
  { label: "Wallet", seg: "" },
  { label: "Transactions", seg: "/transactions" },
  { label: "Send", seg: "/send" },
  { label: "Rewards", seg: "/rewards" },
  { label: "Support", seg: "/support" },
  { label: "Profile", seg: "/profile" },
  { label: "Challenges", seg: "/challenges" },
  { label: "Leaderboard", seg: "/leaderboard" },
];

export default function Shell({ children }: { children: React.ReactNode }) {
  const { tenant, board, refresh, toast, logout } = useSandbox();
  const pathname = usePathname();
  const base = `/t/${tenant}`;
  const prog = board?.progress;
  const pct = prog && prog.max_score ? Math.round((prog.score / prog.max_score) * 100) : 0;
  const mode = board?.mode ?? "guided";

  async function toggleMode() {
    const next = mode === "guided" ? "realistic" : "guided";
    await api.game.mode(tenant, next);
    await refresh();
    toast(`${next === "guided" ? "Guided" : "Realistic"} mode`, "info");
  }

  async function reset() {
    await api.game.reset(tenant);
    logout(); // the reset re-created the accounts, so the old token is stale
    location.reload();
  }

  return (
    <div className="min-h-dvh">
      <header className="sticky top-0 z-30 border-b border-line bg-bg/80 backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center gap-4 px-5 py-3">
          <Link href="/" className="flex items-center gap-2 font-bold">
            <span className="grid h-6 w-6 place-items-center rounded-md bg-accent text-sm text-black">₦</span>
            LeakyLedger
          </Link>
          <nav className="ml-2 hidden items-center gap-1 sm:flex">
            {tabs.map((t) => {
              const href = base + t.seg;
              const active = t.seg === "" ? pathname === base : pathname.startsWith(href);
              return (
                <Link
                  key={t.label}
                  href={href}
                  className={`relative rounded-lg px-3 py-1.5 text-sm transition ${
                    active ? "text-ink" : "text-dim hover:text-ink"
                  }`}
                >
                  {active && (
                    <motion.span
                      layoutId="tab"
                      className="absolute inset-0 -z-10 rounded-lg bg-panel"
                      transition={{ type: "spring", stiffness: 400, damping: 32 }}
                    />
                  )}
                  {t.label}
                </Link>
              );
            })}
          </nav>
          <div className="ml-auto flex items-center gap-2 text-xs">
            <button
              onClick={toggleMode}
              className="rounded-full border border-line px-3 py-1 text-dim hover:text-ink"
              title="Guided shows objectives & hints. Realistic hides them — discover the flaws yourself."
            >
              {mode === "guided" ? "🎯 Guided" : "🕵️ Realistic"}
            </button>
            <button onClick={reset} className="rounded-full border border-line px-3 py-1 text-dim hover:text-ink">
              Reset
            </button>
          </div>
        </div>

        {/* score bar */}
        <div className="mx-auto flex max-w-6xl items-center gap-3 px-5 pb-2.5">
          <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-panel2">
            <motion.div
              className="h-full rounded-full bg-gradient-to-r from-accent to-flag"
              animate={{ width: `${pct}%` }}
              transition={{ type: "spring", stiffness: 120, damping: 20 }}
            />
          </div>
          <span className="tabnum text-xs text-dim">
            {prog ? `${prog.score}/${prog.max_score} pts · ${prog.solved}/${prog.total} solved` : "—"}
          </span>
        </div>
      </header>

      <main className="mx-auto max-w-6xl px-5 py-7">{children}</main>
    </div>
  );
}
