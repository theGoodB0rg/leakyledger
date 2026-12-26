"use client";

import { motion } from "motion/react";
import { useCallback, useEffect, useState } from "react";
import { api, type LeaderRow } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

export default function Leaderboard() {
  const { tenant, board, refresh, toast } = useSandbox();
  const [rows, setRows] = useState<LeaderRow[] | null>(null);
  const [alias, setAlias] = useState("");

  const load = useCallback(() => {
    api.game.leaderboard(tenant).then(({ data }) => setRows(data?.leaderboard ?? []));
  }, [tenant]);
  useEffect(() => {
    load();
    setAlias(board?.alias ?? "");
  }, [load, board?.alias]);

  async function saveAlias() {
    await api.game.alias(tenant, alias.trim());
    await refresh();
    load();
    toast("Name updated", "info");
  }

  return (
    <div className="mx-auto max-w-2xl space-y-5">
      <section className="card p-5">
        <h2 className="font-semibold">Your name on the board</h2>
        <div className="mt-3 flex gap-2">
          <input
            value={alias}
            onChange={(e) => setAlias(e.target.value)}
            maxLength={24}
            placeholder="pick a handle"
            className="flex-1 rounded-lg border border-line bg-bg px-3 py-2 text-sm outline-none focus:border-accent"
          />
          <button onClick={saveAlias} className="rounded-lg bg-accent px-4 py-2 text-sm font-semibold text-black">
            Save
          </button>
        </div>
      </section>

      <section className="card overflow-hidden">
        <h2 className="border-b border-line px-5 py-3 font-semibold">Leaderboard</h2>
        {rows === null ? (
          <div className="space-y-2 p-5">
            {[0, 1, 2].map((i) => (
              <div key={i} className="skeleton h-10 rounded-lg" />
            ))}
          </div>
        ) : rows.length === 0 ? (
          <p className="p-5 text-sm text-muted">No players yet — be the first to score.</p>
        ) : (
          <ul>
            {rows.map((r, i) => (
              <motion.li
                key={r.rank}
                initial={{ opacity: 0, x: -10 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ delay: i * 0.03 }}
                className={`flex items-center gap-4 border-b border-line px-5 py-3 last:border-0 ${
                  r.you ? "bg-accent/5" : ""
                }`}
              >
                <span className={`w-6 text-center font-bold ${r.rank <= 3 ? "text-accent" : "text-muted"}`}>
                  {r.rank}
                </span>
                <span className="flex-1 truncate">
                  {r.alias}
                  {r.you && <span className="ml-2 rounded-full bg-accent/20 px-2 py-0.5 text-[10px] text-accent">you</span>}
                </span>
                <span className="tabnum text-sm text-dim">{r.solved} solved</span>
                <span className="tabnum w-16 text-right font-semibold">{r.score}</span>
              </motion.li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
