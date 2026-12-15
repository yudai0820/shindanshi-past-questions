"use client";

import Link from "next/link";
import { notFound } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { getExam1Session } from "./api";
import { Exam1Practice } from "./Exam1Practice";
import { useLoad } from "./useLoad";

export function Exam1PracticeLoader({
  subjectId,
  year,
}: {
  subjectId: number;
  year: number;
}) {
  const state = useLoad(`${subjectId}/${year}`, () =>
    getExam1Session(subjectId, year),
  );

  if (state.status === "loading") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 px-4 py-8 sm:px-6">
        <p role="status" className="text-muted-foreground">
          問題を読み込み中です…
        </p>
      </main>
    );
  }
  if (state.status === "error") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-4 px-4 py-8 sm:px-6">
        <p role="alert">問題を取得できませんでした。時間をおいてやり直してください。</p>
        <Link href="/exam1" className={cn(buttonVariants({ size: "lg" }))}>
          科目・年度の選択へ戻る
        </Link>
      </main>
    );
  }
  if (state.data === null || state.data.questions.length === 0) notFound();
  return <Exam1Practice session={state.data} />;
}
