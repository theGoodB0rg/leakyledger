"use client";

import { motion } from "motion/react";
import { useState } from "react";
import { api, naira } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

export default function Rewards() {
  const { tenant, token, board, refresh, toast } = useSandbox();
  const [code, setCode] = useState("WELCOME50");
  const [times, setTimes] = useState(0);
  const [bal, setBal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const guided = (board?.mode ?? "guided") === "guided";

  async function redeem() {
    if (!token) return;
    setBusy(true);
    const { status, data } = await api.promo(tenant, token, code.trim());
    setBusy(false);
    if (status === 200) {
      setTimes(data.times);
      setBal(data.balance_kobo);
      toast(`Redeemed ×${data.times}`, "info");
      await refresh();
    } else {
      toast((data as { error?: string })?.error ?? "Invalid code", "error");
    }
  }

  return (
    <div className="mx-auto max-w-lg space-y-5">
      <motion.section
        initial={{ opacity: 0, y: 12 }}
        animate={{ opacity: 1, y: 0 }}
        className="relative overflow-hidden rounded-2xl border border-line bg-gradient-to-br from-flag/15 to-panel p-6"
      >
        <span className="text-xs uppercase tracking-widest text-dim">Welcome offer</span>
        <p className="mt-1 text-2xl font-bold">Get {naira(50000)} free</p>
        <p className="mt-1 text-sm text-dim">Redeem code to top up your wallet.</p>
        <div className="mt-4 flex gap-2">
          <input
            value={code}
            onChange={(e) => setCode(e.target.value)}
            className="flex-1 rounded-lg border border-line bg-bg px-3 py-2 font-mono text-sm uppercase outline-none focus:border-accent"
          />
          <button
            onClick={redeem}
            disabled={busy}
            className="rounded-lg bg-accent px-5 py-2 text-sm font-semibold text-black disabled:opacity-60"
          >
            {busy ? "…" : "Redeem"}
          </button>
        </div>
        {times > 0 && (
          <p className="mt-3 text-sm">
            Redeemed <span className="font-bold text-flag">{times}×</span>
            {bal !== null && <> · balance now {naira(bal)}</>}
          </p>
        )}
        {guided && (
          <p className="mt-3 text-xs text-muted">
            It's a one-time offer… <span className="text-accent">or is it?</span> Try redeeming it again.
          </p>
        )}
      </motion.section>
    </div>
  );
}
