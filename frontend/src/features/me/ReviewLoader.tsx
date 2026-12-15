"use client";

import Link from "next/link";
import { notFound } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { Exam1Practice } from "../exam1/Exam1Practice";
import { useLoad } from "../exam1/useLoad";
import { getReviewSession } from "./api";

export function ReviewLoader({ subjectId }: { subjectId: number }) {
  const state = useLoad(`review/${subjectId}`, () =>
    getReviewSession(subjectId),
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
        <Link href="/me" className={cn(buttonVariants({ size: "lg" }))}>
          学習履歴へ戻る
        </Link>
      </main>
    );
  }
  if (state.data === null) notFound();
  if (state.data.questions.length === 0) {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-4 px-4 py-8 sm:px-6">
        <p role="status">解き直す問題はありません</p>
        <Link href="/me" className={cn(buttonVariants({ size: "lg" }))}>
          学習履歴へ戻る
        </Link>
      </main>
    );
  }
  return (
    <Exam1Practice
      session={state.data}
      backHref="/me"
      backLabel="学習履歴へ戻る"
    />
  );
}
