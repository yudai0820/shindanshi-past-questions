"use client";

import { useEffect, useState } from "react";

import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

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
    <Card className="w-full text-sm">
      <CardHeader>
        <CardTitle>システム状態</CardTitle>
      </CardHeader>
      <CardContent>
        {state.kind === "loading" && (
          <p className="text-muted-foreground">確認中…</p>
        )}
        {state.kind === "error" && (
          <p className="text-destructive">
            API に接続できません（{state.message}）
          </p>
        )}
        {state.kind === "ready" && (
          <dl className="grid grid-cols-[7rem_1fr] items-center gap-y-2">
            <dt className="text-muted-foreground">API</dt>
            <dd>
              <Badge
                variant={state.health.status === "ok" ? "default" : "destructive"}
              >
                {state.health.status === "ok" ? "正常" : "一部異常"}
              </Badge>
            </dd>
            <dt className="text-muted-foreground">データベース</dt>
            <dd>
              <Badge
                variant={
                  state.health.database === "ok" ? "default" : "destructive"
                }
              >
                {state.health.database === "ok" ? "接続OK" : "接続不可"}
              </Badge>
            </dd>
            <dt className="text-muted-foreground">科目マスタ</dt>
            <dd>{state.health.subjects} 件</dd>
          </dl>
        )}
      </CardContent>
    </Card>
  );
}
