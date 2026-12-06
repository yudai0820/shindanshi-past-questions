"use client";

import { useEffect, useState } from "react";

type Health = {
  status: "ok" | "degraded";
  database: "ok" | "unavailable";
  subjects: number;
};

type State =
  | { kind: "loading" }
  | { kind: "ready"; health: Health }
  | { kind: "error"; message: string };

// バックエンド（Go）とデータベースの疎通状況を表示する
export function ApiHealth() {
  const [state, setState] = useState<State>({ kind: "loading" });

  useEffect(() => {
    const controller = new AbortController();
    fetch("/api/health", { signal: controller.signal, cache: "no-store" })
      .then(async (res) => {
        const body = (await res.json()) as Health;
        setState({ kind: "ready", health: body });
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return;
        const message = err instanceof Error ? err.message : "unknown error";
        setState({ kind: "error", message });
      });
    return () => controller.abort();
  }, []);

  return (
    <section className="w-full rounded-lg border border-zinc-200 p-4 text-sm">
      <h2 className="mb-2 font-semibold">システム状態</h2>
      {state.kind === "loading" && <p className="text-zinc-500">確認中…</p>}
      {state.kind === "error" && (
        <p className="text-red-600">API に接続できません（{state.message}）</p>
      )}
      {state.kind === "ready" && (
        <dl className="grid grid-cols-[6rem_1fr] gap-y-1">
          <dt className="text-zinc-500">API</dt>
          <dd>{state.health.status === "ok" ? "✅ 正常" : "⚠️ 一部異常"}</dd>
          <dt className="text-zinc-500">データベース</dt>
          <dd>{state.health.database === "ok" ? "✅ 接続OK" : "❌ 接続不可"}</dd>
          <dt className="text-zinc-500">科目マスタ</dt>
          <dd>{state.health.subjects} 件</dd>
        </dl>
      )}
    </section>
  );
}
