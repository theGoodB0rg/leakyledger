"use client";

import { motion } from "motion/react";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

export default function Profile() {
  const { tenant, token, board, refresh, toast } = useSandbox();
  const [name, setName] = useState("");
  const [avatar, setAvatar] = useState("");
  const [fetchOut, setFetchOut] = useState<Record<string, unknown> | null>(null);
  const [busy, setBusy] = useState(false);
  const guided = (board?.mode ?? "guided") === "guided";

  useEffect(() => {
    if (!token) return;
    api.profile.get(tenant, token).then(({ data }) => {
      setName(data?.display_name ?? "");
      setAvatar(data?.avatar ?? "");
    });
  }, [tenant, token]);

  async function save() {
    if (!token) return;
    setBusy(true);
    const { data } = await api.profile.set(tenant, token, name, avatar);
    setBusy(false);
    setFetchOut((data?.avatar_fetch as Record<string, unknown>) ?? null);
    await refresh();
    toast("Profile saved", "info");
  }

  const reachedInternal = fetchOut?.reached === "internal resource";

  return (
    <motion.div initial={{ opacity: 0, y: 12 }} animate={{ opacity: 1, y: 0 }} className="mx-auto max-w-lg space-y-5">
      <section className="card p-6">
        <h2 className="text-lg font-semibold">Profile</h2>
        <div className="mt-4 space-y-3">
          <label className="block">
            <span className="mb-1 block text-xs text-dim">Display name</span>
            <input value={name} onChange={(e) => setName(e.target.value)} className={inp} />
          </label>
          <label className="block">
            <span className="mb-1 block text-xs text-dim">Avatar URL</span>
            <input value={avatar} onChange={(e) => setAvatar(e.target.value)} placeholder="https://…/me.png" className={inp} />
            {guided && (
              <span className="mt-1 block text-xs text-muted">
                We fetch this URL to verify the image. <span className="text-accent">Where could you point it?</span>
              </span>
            )}
          </label>
          <button
            onClick={save}
            disabled={busy}
            className="w-full rounded-lg bg-accent px-4 py-2.5 font-semibold text-black disabled:opacity-60"
          >
            {busy ? "Saving…" : "Save profile"}
          </button>
        </div>
      </section>

      {fetchOut && (
        <motion.section
          initial={{ opacity: 0, height: 0 }}
          animate={{ opacity: 1, height: "auto" }}
          className={`card p-5 ${reachedInternal ? "border-bad/50" : ""}`}
        >
          <h3 className="mb-2 text-sm font-semibold">Avatar fetch result</h3>
          <pre className={`overflow-x-auto rounded-lg border p-3 font-mono text-xs ${reachedInternal ? "border-bad/40 bg-bad/5 text-bad" : "border-line bg-bg text-dim"}`}>
            {JSON.stringify(fetchOut, null, 2)}
          </pre>
        </motion.section>
      )}
    </motion.div>
  );
}

const inp =
  "w-full rounded-[10px] border border-line bg-bg px-3 py-2.5 text-[15px] outline-none focus:border-accent";
