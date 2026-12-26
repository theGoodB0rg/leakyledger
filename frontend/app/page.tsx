"use client";

import { motion } from "motion/react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { api } from "@/lib/api";

const flaws = [
  { t: "Broken access control", d: "Read accounts and transactions that aren't yours.", c: "#60a5fa" },
  { t: "SQL injection", d: "Make the database spill its secrets through a search box.", c: "#34d399" },
  { t: "Business logic", d: "Mint money twice; grant yourself admin at sign-up.", c: "#ffc84a" },
  { t: "Broken auth", d: "Forge an unsigned JWT and walk into the admin panel.", c: "#a78bfa" },
  { t: "Info disclosure", d: "Coax stack traces and internals out of error pages.", c: "#fb7185" },
  { t: "Capture the flag", d: "Steal the admin's secret and submit it for points.", c: "#f472b6" },
];

export default function Landing() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);

  async function start() {
    setLoading(true);
    const { data } = await api.newSandbox();
    if (data?.tenant) router.push(`/t/${data.tenant}`);
    else setLoading(false);
  }

  return (
    <div className="min-h-dvh">
      <header className="mx-auto flex max-w-6xl items-center justify-between px-6 py-5">
        <div className="flex items-center gap-2 text-lg font-bold">
          <span className="grid h-7 w-7 place-items-center rounded-lg bg-accent text-black">₦</span>
          LeakyLedger
        </div>
        <a
          href="https://github.com/theGoodB0rg/leakyledger"
          target="_blank"
          rel="noopener"
          className="rounded-full border border-line px-4 py-1.5 text-sm text-dim hover:text-ink"
        >
          GitHub
        </a>
      </header>

      <main className="mx-auto max-w-6xl px-6">
        <section className="py-16 sm:py-24">
          <motion.div
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5 }}
            className="mb-4 inline-flex items-center gap-2 rounded-full border border-line bg-panel px-3 py-1 text-xs text-dim"
          >
            <span className="h-2 w-2 rounded-full bg-good" /> a security lab · no real money or data
          </motion.div>

          <motion.h1
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.55, delay: 0.05 }}
            className="max-w-3xl text-5xl font-extrabold leading-[1.05] sm:text-6xl"
          >
            A wallet app that's{" "}
            <span className="bg-gradient-to-r from-accent to-flag bg-clip-text text-transparent">
              meant to be broken
            </span>
            .
          </motion.h1>

          <motion.p
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.55, delay: 0.12 }}
            className="mt-5 max-w-2xl text-lg text-dim"
          >
            LeakyLedger looks like a real fintech app — but it's a hands-on hacking range.
            Spin up your own private sandbox, break broken access control, SQL injection, JWT and
            business-logic flaws, and watch each one score on the leaderboard.
          </motion.p>

          <motion.div
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.55, delay: 0.2 }}
            className="mt-8 flex flex-wrap items-center gap-3"
          >
            <button
              onClick={start}
              disabled={loading}
              className="rounded-xl bg-accent px-6 py-3 text-base font-bold text-black transition hover:brightness-110 disabled:opacity-60"
            >
              {loading ? "Spinning up…" : "Spin up your sandbox →"}
            </button>
            <a
              href="https://github.com/theGoodB0rg/leakyledger#readme"
              target="_blank"
              rel="noopener"
              className="rounded-xl border border-line px-6 py-3 text-base text-ink hover:bg-panel"
            >
              How it works
            </a>
          </motion.div>
        </section>

        <section className="pb-24">
          <h2 className="mb-6 text-sm font-semibold uppercase tracking-widest text-muted">
            What you'll break
          </h2>
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {flaws.map((f, i) => (
              <motion.div
                key={f.t}
                initial={{ opacity: 0, y: 18 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true, margin: "-60px" }}
                transition={{ duration: 0.4, delay: i * 0.05 }}
                whileHover={{ y: -4 }}
                className="card p-5"
                style={{ borderLeft: `3px solid ${f.c}` }}
              >
                <h3 className="font-semibold">{f.t}</h3>
                <p className="mt-1 text-sm text-dim">{f.d}</p>
              </motion.div>
            ))}
          </div>
          <p className="mt-8 max-w-2xl text-sm text-muted">
            Every objective is scored, with hints and a leaderboard. Each sandbox is yours alone —
            your attacks never affect other players. Flip to a hardened build to see the fix for any
            flaw you land.
          </p>
        </section>
      </main>

      <footer className="border-t border-line py-8 text-center text-sm text-muted">
        LeakyLedger · deliberately vulnerable demo wallet ·{" "}
        <a className="text-dim hover:text-ink" href="https://github.com/theGoodB0rg/leakyledger">
          source &amp; write-ups
        </a>
      </footer>
    </div>
  );
}
