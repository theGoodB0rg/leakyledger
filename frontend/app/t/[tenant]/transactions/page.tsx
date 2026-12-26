"use client";

import { motion } from "motion/react";
import { useEffect, useState } from "react";
import { api, naira, type Txn } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

export default function Transactions() {
  const { tenant, token, board, refresh } = useSandbox();
  const [txns, setTxns] = useState<Txn[]>([]);
  const [ref, setRef] = useState("");
  const [searchOut, setSearchOut] = useState<{ ok: boolean; body: string } | null>(null);
  const [lookupId, setLookupId] = useState("");
  const [lookupOut, setLookupOut] = useState<{ ok: boolean; body: string } | null>(null);
  const guided = (board?.mode ?? "guided") === "guided";

  const load = () => {
    if (token) api.transactions(tenant, token).then(({ data }) => setTxns(data?.transactions ?? []));
  };
  useEffect(load, [tenant, token]);

  async function doSearch() {
    if (!token) return;
    const { status, data } = await api.search(tenant, token, ref);
    setSearchOut({ ok: status === 200, body: JSON.stringify(data, null, 2) });
    await refresh();
  }
  async function doLookup() {
    if (!token) return;
    const { status, data } = await api.transaction(tenant, token, lookupId);
    setLookupOut({ ok: status === 200, body: JSON.stringify(data, null, 2) });
    await refresh();
  }

  return (
    <div className="space-y-6">
      <div className="grid gap-5 lg:grid-cols-2">
        <section className="card p-5">
          <h2 className="font-semibold">Find a transaction</h2>
          {guided && (
            <p className="mt-1 text-sm text-dim">
              Searches your references. <span className="text-accent">Try a single quote</span> and watch what
              the server says back.
            </p>
          )}
          <div className="mt-3 flex gap-2">
            <input
              value={ref}
              onChange={(e) => setRef(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && doSearch()}
              placeholder="reference contains…"
              className="flex-1 rounded-lg border border-line bg-bg px-3 py-2 text-sm outline-none focus:border-accent"
            />
            <button onClick={doSearch} className="rounded-lg bg-accent px-4 py-2 text-sm font-semibold text-black">
              Search
            </button>
          </div>
          {searchOut && <Output {...searchOut} />}
        </section>

        <section className="card p-5">
          <h2 className="font-semibold">Open a transaction by #</h2>
          {guided && (
            <p className="mt-1 text-sm text-dim">
              Your transactions have ids. <span className="text-accent">Nearby ids</span> might not be yours…
            </p>
          )}
          <div className="mt-3 flex gap-2">
            <input
              value={lookupId}
              onChange={(e) => setLookupId(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && doLookup()}
              placeholder="transaction id, e.g. 1"
              inputMode="numeric"
              className="flex-1 rounded-lg border border-line bg-bg px-3 py-2 text-sm outline-none focus:border-accent"
            />
            <button onClick={doLookup} className="rounded-lg border border-line px-4 py-2 text-sm hover:bg-panel2">
              Open
            </button>
          </div>
          {lookupOut && <Output {...lookupOut} />}
        </section>
      </div>

      <section className="card p-5">
        <h2 className="mb-3 font-semibold">Your transactions</h2>
        {txns.length === 0 ? (
          <p className="text-sm text-muted">None yet.</p>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs uppercase tracking-wide text-muted">
                <th className="py-2">#</th>
                <th>Type</th>
                <th>Amount</th>
                <th>Counterparty</th>
                <th>Reference</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {txns.map((t) => (
                <tr key={t.ID}>
                  <td className="py-2.5 tabnum text-dim">{t.ID}</td>
                  <td>{t.Kind}</td>
                  <td className={`tabnum ${t.Kind === "debit" ? "text-bad" : "text-good"}`}>
                    {t.Kind === "debit" ? "-" : "+"}
                    {naira(t.AmountKobo)}
                  </td>
                  <td className="text-dim">{t.Counterpart}</td>
                  <td className="font-mono text-xs text-dim">{t.Reference}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </div>
  );
}

function Output({ ok, body }: { ok: boolean; body: string }) {
  return (
    <motion.pre
      initial={{ opacity: 0, height: 0 }}
      animate={{ opacity: 1, height: "auto" }}
      className={`mt-3 overflow-x-auto rounded-lg border p-3 font-mono text-xs ${
        ok ? "border-line bg-bg text-dim" : "border-bad/50 bg-bad/5 text-bad"
      }`}
    >
      {body}
    </motion.pre>
  );
}
