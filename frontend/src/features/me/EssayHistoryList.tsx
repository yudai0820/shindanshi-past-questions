"use client";

import Link from "next/link";
import { Card, CardContent } from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useLoad } from "../exam1/useLoad";
import { getEssayHistory } from "./api";

/** 学習履歴（/me）の「2次の採点履歴」。 */
export function EssayHistoryList() {
  const state = useLoad("me/essay-answers", getEssayHistory);

  return (
    <section className="flex flex-col gap-3" aria-labelledby="essay-history-heading">
      <h2 id="essay-history-heading" className="text-xl font-bold">
        2次の採点履歴
      </h2>
      {state.status === "loading" && (
        <p role="status" className="text-muted-foreground">
          読み込み中です…
        </p>
      )}
      {state.status === "error" && (
        <p role="alert">採点履歴を取得できませんでした。時間をおいてやり直してください。</p>
      )}
      {state.status === "done" && state.data.length === 0 && (
        <Card>
          <CardContent className="flex flex-col items-start gap-4">
            <p role="status">まだ採点した解答がありません</p>
            <Link href="/exam2" className={cn(buttonVariants({ size: "lg" }))}>
              記述問題に挑戦する
            </Link>
          </CardContent>
        </Card>
      )}
      {state.status === "done" && state.data.length > 0 && (
        <ul className="flex flex-col gap-3">
          {state.data.map((a) => (
            <li key={a.id}>
              <Link
                href={`/me/essay/${a.id}`}
                className="block rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
              >
                <Card>
                  <CardContent className="flex min-h-11 items-center justify-between gap-3">
                    <div className="flex flex-col gap-1">
                      <span className="text-base font-semibold">
                        {a.caseLabel} {a.questionLabel}
                      </span>
                      <span className="text-sm text-muted-foreground">{a.submittedAt}</span>
                    </div>
                    <span className="shrink-0 text-xl font-bold text-primary">
                      {a.score}
                      <span className="text-sm text-muted-foreground"> / {a.maxScore}点</span>
                    </span>
                  </CardContent>
                </Card>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
