"use client";

import { useEffect, useState } from "react";
import { api, type Msg } from "@/lib/api";
import { useSandbox } from "@/components/Sandbox";

export default function Support() {
  const { tenant, token, board, refresh } = useSandbox();
  const [msgs, setMsgs] = useState<Msg[]>([]);
  const [body, setBody] = useState("");
  const guided = (board?.mode ?? "guided") === "guided";

  const load = () => {
    if (token) api.support.list(tenant, token).then(({ data }) => setMsgs(data?.messages ?? []));
  };
  useEffect(load, [tenant, token]);

  async function send() {
    if (!token || !body.trim()) return;
    const { data } = await api.support.post(tenant, token, body);
    setMsgs(data?.messages ?? []);
    setBody("");
    await refresh();
  }

  return (
    <div className="mx-auto max-w-2xl">
      <div className="card flex h-[70vh] flex-col p-5">
        <div className="flex items-center gap-3 border-b border-line pb-3">
          <span className="grid h-9 w-9 place-items-center rounded-full bg-info/20 text-info">🎧</span>
          <div>
            <h2 className="font-semibold">Support</h2>
            <p className="text-xs text-good">● online</p>
          </div>
        </div>
        {guided && (
          <p className="mt-3 text-sm text-dim">
            Chat with support. <span className="text-accent">Messages are rendered as HTML</span> — so what
            you send could run in whoever reads it.
          </p>
        )}

        <div className="mt-3 flex-1 space-y-3 overflow-y-auto pr-1">
          {msgs.length === 0 ? (
            <p className="text-sm text-muted">No messages yet. Say hi.</p>
          ) : (
            msgs.map((m) => {
              const agent = m.author === "Support agent";
              return (
                <div key={m.id} className={`flex ${agent ? "" : "justify-end"}`}>
                  <div className={`max-w-[80%] rounded-2xl px-4 py-2 text-sm ${agent ? "bg-panel2" : "bg-accent/15"}`}>
                    <p className="mb-0.5 text-[11px] text-muted">{m.author}</p>
                    {/* VULN: rendered unescaped — stored XSS fires here */}
                    <div dangerouslySetInnerHTML={{ __html: m.body }} />
                  </div>
                </div>
              );
            })
          )}
        </div>

        <div className="mt-3 flex gap-2 border-t border-line pt-3">
          <input
            value={body}
            onChange={(e) => setBody(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && send()}
            placeholder="Type a message…"
            className="flex-1 rounded-lg border border-line bg-bg px-3 py-2 text-sm outline-none focus:border-accent"
          />
          <button onClick={send} className="rounded-lg bg-accent px-4 py-2 text-sm font-semibold text-black">
            Send
          </button>
        </div>
      </div>
    </div>
  );
}
