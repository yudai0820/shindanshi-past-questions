"use client";

import Link from "next/link";
import { Card, CardContent } from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useLoad } from "../exam1/useLoad";
import { getMyStats } from "./api";
import { EssayHistoryList } from "./EssayHistoryList";
import { accuracyRate, hasNoAnswers, isBelowCutoff } from "./stats";

export function MyStats() {
  const state = useLoad("me/stats", getMyStats);

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 py-8 sm:px-6 sm:py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">中小企業診断士試験対策</p>
        <h1 className="text-2xl font-bold">学習履歴</h1>
        <p className="text-muted-foreground">
          科目ごとの正答率です。同じ問題は直近の解答で数えます。
        </p>
      </header>

      {state.status === "loading" && (
        <p role="status" className="text-muted-foreground">
          読み込み中です…
        </p>
      )}
      {state.status === "error" && (
        <p role="alert">学習履歴を取得できませんでした。時間をおいてやり直してください。</p>
      )}
      {state.status === "done" && hasNoAnswers(state.data) && (
        <Card>
          <CardContent className="flex flex-col items-start gap-4">
            <p role="status">まだ解答がありません</p>
            <Link href="/exam1" className={cn(buttonVariants({ size: "lg" }))}>
              過去問を解く
            </Link>
          </CardContent>
        </Card>
      )}
      {state.status === "done" && !hasNoAnswers(state.data) && (
        <ul className="flex flex-col gap-3">
          {state.data.map((s) => {
            const rate = accuracyRate(s.answered, s.correct);
            const warn = isBelowCutoff(s.answered, s.correct);
            const wrong = s.answered - s.correct;
            return (
              <li key={s.subjectId}>
                <Card>
                  <CardContent className="flex flex-col gap-3">
                    <div className="flex items-start justify-between gap-2">
                      <h2 className="text-base font-semibold">{s.name}</h2>
                      {warn && (
                        <span className="shrink-0 rounded-full border border-incorrect bg-incorrect-soft px-2 py-0.5 text-xs font-bold text-incorrect">
                          要注意
                        </span>
                      )}
                    </div>
                    <p
                      className={cn(
                        "text-2xl font-bold",
                        warn ? "text-incorrect" : "text-primary",
                      )}
                    >
                      {rate === null ? "—" : `${rate}%`}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      {s.answered}問中{s.correct}問正解
                      {warn && "（足切りの基準 40% 未満）"}
                    </p>
                    {wrong > 0 && (
                      <Link
                        href={`/me/review/${s.subjectId}`}
                        className={cn(
                          buttonVariants({ variant: "outline", size: "lg" }),
                          "min-h-11 w-full",
                        )}
                      >
                        間違えた問題を解き直す（{wrong}問）
                      </Link>
                    )}
                  </CardContent>
                </Card>
              </li>
            );
          })}
        </ul>
      )}

      <EssayHistoryList />
    </main>
  );
}
