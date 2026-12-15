"use client";

import Link from "next/link";
import { notFound } from "next/navigation";
import { Card, CardContent } from "@/components/ui/card";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useLoad } from "../exam1/useLoad";
import { ScoringResultCard } from "../exam2/ScoringResultCard";
import { getEssayHistoryDetail } from "./api";

const BACK = (
  <Link href="/me" className={cn(buttonVariants({ variant: "outline", size: "lg" }), "min-h-11")}>
    学習履歴へ戻る
  </Link>
);

/** 採点履歴の1件（解答と採点結果の再表示）。 */
export function EssayHistoryDetailView({ id }: { id: string }) {
  const state = useLoad(`me/essay-answers/${id}`, () => getEssayHistoryDetail(id));

  if (state.status === "loading") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 px-4 py-8 sm:px-6">
        <p role="status" className="text-muted-foreground">
          読み込み中です…
        </p>
      </main>
    );
  }
  if (state.status === "error") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-4 px-4 py-8 sm:px-6">
        <p role="alert">採点履歴を取得できませんでした。時間をおいてやり直してください。</p>
        {BACK}
      </main>
    );
  }
  if (state.data === null) notFound();
  const d = state.data;

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 py-8 sm:px-6 sm:py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">
          {d.caseLabel}　{d.caseTitle}
        </p>
        <h1 className="text-2xl font-bold">{d.questionLabel}</h1>
        <p className="text-sm text-muted-foreground">{d.submittedAt} に採点</p>
      </header>

      <Card aria-label="設問">
        <CardContent className="flex flex-col gap-2">
          <h2 className="text-base font-semibold">設問（{d.limit}字以内）</h2>
          <p className="whitespace-pre-wrap text-base leading-8">{d.questionText}</p>
        </CardContent>
      </Card>

      <Card aria-label="あなたの解答">
        <CardContent className="flex flex-col gap-2">
          <h2 className="text-base font-semibold">あなたの解答</h2>
          <p className="whitespace-pre-wrap text-base leading-8">{d.answer}</p>
        </CardContent>
      </Card>

      <ScoringResultCard result={d.result} />

      <p role="note" className="rounded-lg bg-muted p-4 text-sm text-muted-foreground">
        この点数と講評は AI による参考評価です。試験の公式な採点基準や模範解答に基づくものではありません。
      </p>

      {BACK}
    </main>
  );
}
