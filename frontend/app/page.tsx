"use client";

import { motion } from "motion/react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { api } from "@/lib/api";
import { APK_URL } from "@/lib/site";

const flaws = [
  { t: "Broken access control", d: "Read receipts that aren't yours. Make the server fetch what it shouldn't.", c: "#60a5fa" },
  { t: "Injection", d: "Make the database spill through a search box. Plant a script in a chat.", c: "#34d399" },
  { t: "Business logic", d: "Mint money twice, reuse a one-time bonus, grant yourself admin at sign-up.", c: "#ffc84a" },
  { t: "Broken auth", d: "Forge an unsigned JWT, walk into the admin panel and take the flag.", c: "#a78bfa" },
  { t: "Info disclosure", d: "Coax database errors and internals out of error responses.", c: "#fb7185" },
  { t: "Mobile app flaws", d: "Pull a baked-in key out of the APK. Fire a link that moves money.", c: "#22d3ee" },
];

const facts = [
  { n: "12", l: "scored challenges" },
  { n: "6", l: "vulnerability classes" },
  { n: "2", l: "surfaces: web + Android" },
  { n: "1", l: "private sandbox each" },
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
            LeakyLedger looks like a real fintech app, but it's a hands-on hacking range. Spin up
            your own private sandbox, break broken access control, SQL injection, forged tokens and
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

          <motion.dl
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.55, delay: 0.28 }}
            className="mt-12 grid max-w-3xl grid-cols-2 gap-x-8 gap-y-5 sm:grid-cols-4"
          >
            {facts.map((f) => (
              <div key={f.l}>
                <dt className="tabnum text-3xl font-extrabold text-ink">{f.n}</dt>
                <dd className="mt-1 text-sm text-dim">{f.l}</dd>
              </div>
            ))}
          </motion.dl>
        </section>

        <section className="pb-20">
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
            Every objective is scored, with hints and a leaderboard. Each sandbox is yours alone, so
            your attacks never affect other players. The source ships a hardened build that fixes
            every flaw, so you can read the fix for anything you land.
          </p>
        </section>
      </main>

      <section className="mx-auto max-w-6xl px-6 pb-24">
        <motion.div
          initial={{ opacity: 0, y: 18 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-60px" }}
          transition={{ duration: 0.45 }}
          className="card flex flex-col gap-6 overflow-hidden p-7 sm:flex-row sm:items-center sm:justify-between"
          style={{ borderLeft: "3px solid #22d3ee" }}
        >
          <div className="max-w-xl">
            <h2 className="text-2xl font-bold">The same wallet, on Android</h2>
            <p className="mt-2 text-dim">
              A native Android app runs against the same sandbox. Open it with your sandbox code and
              your score follows you. It brings its own flaws: a key baked into the APK, a chat that
              runs scripts, and a deep link that sends money without asking.
            </p>
          </div>
          <a
            href={APK_URL}
            target="_blank"
            rel="noopener"
            className="shrink-0 rounded-xl border border-line px-6 py-3 text-center text-base font-semibold text-ink hover:bg-panel2"
          >
            Get the Android app
          </a>
        </motion.div>
      </section>

      <footer className="border-t border-line py-8 text-center text-sm text-muted">
        LeakyLedger · deliberately vulnerable demo wallet ·{" "}
        <a className="text-dim hover:text-ink" href="https://github.com/theGoodB0rg/leakyledger">
          source &amp; write-ups
        </a>
      </footer>
    </div>
  );
}
