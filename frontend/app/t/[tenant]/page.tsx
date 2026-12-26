"use client";

import { motion } from "motion/react";
import Link from "next/link";
import { useEffect, useState } from "react";
import { api, naira, type Txn } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";
import { APK_URL } from "@/lib/site";

export default function Dashboard() {
  const { tenant, token } = useSandbox();
  const [balance, setBalance] = useState<number | null>(null);
  const [txns, setTxns] = useState<Txn[] | null>(null);

  useEffect(() => {
    if (!token) return;
    api.wallet(tenant, token).then(({ data }) => setBalance(data?.balance_kobo ?? 0));
    api.transactions(tenant, token).then(({ data }) => setTxns(data?.transactions ?? []));
  }, [tenant, token]);

  return (
    <div className="space-y-6">
      <motion.section
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: 1, y: 0 }}
        className="relative overflow-hidden rounded-2xl border border-line bg-gradient-to-br from-panel2 to-panel p-7"
      >
        <div className="absolute -right-10 -top-10 h-40 w-40 rounded-full bg-accent/10 blur-2xl" />
        <p className="text-xs uppercase tracking-widest text-dim">Balance</p>
        <p className="tabnum mt-1 text-4xl font-extrabold sm:text-5xl">
          {balance === null ? <span className="skeleton inline-block h-12 w-56 rounded-lg" /> : naira(balance)}
        </p>
        <p className="mt-2 text-sm text-muted">you@leakyledger.lab · sandbox {tenant}</p>
        <div className="mt-5 flex gap-2">
          <Link href={`/t/${tenant}/send`} className="rounded-lg bg-accent px-4 py-2 text-sm font-semibold text-black">
            Send money
          </Link>
          <Link
            href={`/t/${tenant}/challenges`}
            className="rounded-lg border border-line px-4 py-2 text-sm hover:bg-panel2"
          >
            Challenges
          </Link>
        </div>
      </motion.section>

      <section className="card p-5">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-semibold">Recent transactions</h2>
          <Link href={`/t/${tenant}/transactions`} className="text-sm text-dim hover:text-ink">
            View all →
          </Link>
        </div>
        {txns === null ? (
          <div className="space-y-2">
            {[0, 1, 2].map((i) => (
              <div key={i} className="skeleton h-12 rounded-lg" />
            ))}
          </div>
        ) : txns.length === 0 ? (
          <p className="text-sm text-muted">No transactions yet.</p>
        ) : (
          <ul className="divide-y divide-line">
            {txns.slice(0, 6).map((t) => (
              <li key={t.ID} className="flex items-center justify-between py-3">
                <div>
                  <p className="text-sm">{t.Note || t.Counterpart || t.Kind}</p>
                  <p className="text-xs text-muted">
                    #{t.ID} · {new Date(t.CreatedAt).toLocaleDateString()}
                  </p>
                </div>
                <span className={`tabnum font-semibold ${t.Kind === "debit" ? "text-bad" : "text-good"}`}>
                  {t.Kind === "debit" ? "-" : "+"}
                  {naira(t.AmountKobo)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section
        className="card flex flex-col gap-4 p-5 sm:flex-row sm:items-center sm:justify-between"
        style={{ borderLeft: "3px solid #22d3ee" }}
      >
        <div>
          <h2 className="font-semibold">Take this sandbox to your phone</h2>
          <p className="mt-1 text-sm text-dim">
            Install the Android app, choose "I already have a sandbox code" and enter{" "}
            <code className="rounded bg-bg px-1.5 py-0.5 font-mono text-ink">{tenant}</code>. Your score
            follows you, and two challenges live only in the app.
          </p>
        </div>
        <a
          href={APK_URL}
          target="_blank"
          rel="noopener"
          className="shrink-0 rounded-lg border border-line px-4 py-2 text-center text-sm hover:bg-panel2"
        >
          Get the Android app
        </a>
      </section>
    </div>
  );
}
