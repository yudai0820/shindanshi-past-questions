"use client";

import Link from "next/link";
import { notFound } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { useLoad } from "../exam1/useLoad";
import { getCase } from "./api";
import { Exam2Workspace } from "./Exam2Workspace";

export function Exam2CaseLoader({ caseId }: { caseId: string }) {
  const state = useLoad(caseId, () => getCase(caseId));

  if (state.status === "loading") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 px-4 py-8 sm:px-6">
        <p role="status" className="text-muted-foreground">
          事例を読み込み中です…
        </p>
      </main>
    );
  }
  if (state.status === "error") {
    return (
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-4 px-4 py-8 sm:px-6">
        <p role="alert">事例を取得できませんでした。時間をおいてやり直してください。</p>
        <Link href="/exam2" className={cn(buttonVariants({ size: "lg" }))}>
          事例の選択へ戻る
        </Link>
      </main>
    );
  }
  if (state.data === null || state.data.questions.length === 0) notFound();
  return <Exam2Workspace data={state.data} />;
}
