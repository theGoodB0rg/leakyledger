"use client";

import { AnimatePresence, motion } from "motion/react";
import { useState } from "react";
import { api, type Challenge } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

const catColor: Record<string, string> = {
  "access-control": "#60a5fa",
  injection: "#34d399",
  "business-logic": "#ffc84a",
  auth: "#a78bfa",
  disclosure: "#fb7185",
  mobile: "#22d3ee",
};
const catLabel: Record<string, string> = {
  "access-control": "Access control",
  injection: "Injection",
  "business-logic": "Business logic",
  auth: "Authentication",
  disclosure: "Disclosure",
  mobile: "Mobile (Android app)",
};

export default function Challenges() {
  const { board } = useSandbox();
  const prog = board?.progress;
  const realistic = (board?.mode ?? "guided") === "realistic";

  if (!prog) return <div className="skeleton h-40 rounded-2xl" />;

  if (realistic) {
    return (
      <div className="mx-auto max-w-lg text-center">
        <div className="card p-8">
          <p className="text-5xl font-extrabold text-flag">
            {prog.solved}
            <span className="text-2xl text-muted">/{prog.total}</span>
          </p>
          <p className="mt-2 text-dim">challenges solved · {prog.score} pts</p>
          <p className="mt-4 text-sm text-muted">
            Realistic mode hides objectives and hints — poke at the app and discover the flaws yourself.
            Switch to <span className="text-ink">Guided</span> (top right) for the full briefing.
          </p>
        </div>
      </div>
    );
  }

  const groups = Array.from(new Set(prog.challenges.map((c) => c.category)));

  return (
    <div className="space-y-8">
      {groups.map((cat) => (
        <section key={cat}>
          <h2 className="mb-3 flex items-center gap-2 text-sm font-semibold uppercase tracking-widest text-muted">
            <span className="h-2.5 w-2.5 rounded-full" style={{ background: catColor[cat] }} />
            {catLabel[cat] ?? cat}
          </h2>
          <div className="grid gap-4 md:grid-cols-2">
            {prog.challenges.filter((c) => c.category === cat).map((c) => (
              <ChallengeCard key={c.id} c={c} />
            ))}
          </div>
        </section>
      ))}
    </div>
  );
}

function ChallengeCard({ c }: { c: Challenge }) {
  const { tenant, refresh, toast } = useSandbox();
  const [shown, setShown] = useState(0);
  const [flag, setFlag] = useState("");
  const [busy, setBusy] = useState(false);
  const color = catColor[c.category] ?? "#9aa4b2";
  const locked = !c.unlocked && !c.solved;

  async function submit() {
    setBusy(true);
    const { data } = await api.game.flag(tenant, c.id, flag.trim());
    setBusy(false);
    if (data?.solved) {
      await refresh();
    } else {
      toast("That flag isn't right", "error");
    }
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 14 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true }}
      className={`card overflow-hidden p-5 transition ${c.solved ? "border-good/50" : ""} ${locked ? "opacity-55" : ""}`}
      style={{ borderLeft: `3px solid ${c.solved ? "#34d399" : color}` }}
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="font-semibold">
            {c.solved && <span className="mr-1 text-good">✓</span>}
            {c.title}
          </h3>
          <div className="mt-1 flex items-center gap-2 text-xs text-muted">
            <Badge>{c.difficulty}</Badge>
            <span>{c.points} pts</span>
            {c.flag && <Badge accent>flag</Badge>}
          </div>
        </div>
      </div>

      {locked ? (
        <p className="mt-3 text-sm text-muted">🔒 Solve its prerequisites first.</p>
      ) : c.solved ? (
        <p className="mt-3 text-sm text-good">Solved. Nicely done.</p>
      ) : (
        <>
          <p className="mt-3 text-sm text-dim">{c.brief}</p>
          <p className="mt-1 text-xs text-muted">
            Where: <span className="font-mono">{c.where}</span>
          </p>

          <div className="mt-3 flex flex-wrap items-center gap-2">
            {shown < c.hints.length && (
              <button
                onClick={() => setShown((n) => n + 1)}
                className="rounded-full border border-line px-3 py-1 text-xs text-dim hover:text-ink"
              >
                💡 Hint ({c.hints.length - shown})
              </button>
            )}
          </div>
          <AnimatePresence>
            {c.hints.slice(0, shown).map((h, i) => (
              <motion.p
                key={i}
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: "auto" }}
                className="mt-2 rounded-lg bg-panel2 px-3 py-2 text-xs text-dim"
              >
                {h}
              </motion.p>
            ))}
          </AnimatePresence>

          {c.flag && (
            <div className="mt-3 flex gap-2">
              <input
                value={flag}
                onChange={(e) => setFlag(e.target.value)}
                placeholder="FLAG{…}"
                className="flex-1 rounded-lg border border-line bg-bg px-3 py-1.5 font-mono text-xs outline-none focus:border-flag"
              />
              <button
                onClick={submit}
                disabled={busy}
                className="rounded-lg bg-flag px-3 py-1.5 text-xs font-semibold text-black disabled:opacity-60"
              >
                Submit
              </button>
            </div>
          )}
        </>
      )}
    </motion.div>
  );
}

function Badge({ children, accent }: { children: React.ReactNode; accent?: boolean }) {
  return (
    <span
      className={`rounded-full px-2 py-0.5 text-[10px] uppercase tracking-wide ${
        accent ? "bg-flag/20 text-flag" : "bg-panel2 text-dim"
      }`}
    >
      {children}
    </span>
  );
}
