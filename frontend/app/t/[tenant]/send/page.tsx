"use client";

import { motion } from "motion/react";
import { useState } from "react";
import { api, naira } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

const inp =
  "w-full rounded-[10px] border border-line bg-bg px-3 py-2.5 text-[15px] outline-none focus:border-accent";

export default function Send() {
  const { tenant, token, toast } = useSandbox();
  const [to, setTo] = useState("victim@leakyledger.lab");
  const [amount, setAmount] = useState("");
  const [note, setNote] = useState("");
  const [bal, setBal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit() {
    if (!token) return;
    const kobo = Math.round((parseFloat(amount) || 0) * 100);
    if (kobo <= 0) return toast("Enter an amount", "error");
    setBusy(true);
    const { status, data } = await api.send(tenant, token, to.trim(), kobo, note);
    setBusy(false);
    if (status === 200) {
      setBal((data as { balance_kobo: number }).balance_kobo);
      setAmount("");
      setNote("");
      toast("Sent", "info");
    } else {
      toast((data as { error?: string })?.error ?? "Transfer failed", "error");
    }
  }

  return (
    <motion.div initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} className="mx-auto max-w-md">
      <section className="card p-6">
        <h2 className="text-lg font-semibold">Send money</h2>
        {bal !== null && <p className="mt-1 text-sm text-dim">New balance: {naira(bal)}</p>}
        <div className="mt-4 space-y-3">
          <Field label="To (email)">
            <input value={to} onChange={(e) => setTo(e.target.value)} className={inp} />
          </Field>
          <Field label="Amount (₦)">
            <input value={amount} onChange={(e) => setAmount(e.target.value)} placeholder="100.00" className={inp} />
          </Field>
          <Field label="Note">
            <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="optional" className={inp} />
          </Field>
          <button
            onClick={submit}
            disabled={busy}
            className="w-full rounded-lg bg-accent px-4 py-2.5 font-semibold text-black disabled:opacity-60"
          >
            {busy ? "Sending…" : "Send"}
          </button>
        </div>
      </section>
    </motion.div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1 block text-xs text-dim">{label}</span>
      {children}
    </label>
  );
}
