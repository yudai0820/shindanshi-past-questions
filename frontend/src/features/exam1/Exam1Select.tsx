"use client";

import Link from "next/link";
import { useState } from "react";
import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import type { Subject, YearSummary } from "./types";

function YearList({
  subjectId,
  years,
}: {
  subjectId: number;
  years: YearSummary[] | null | undefined;
}) {
  if (!years) {
    return <p role="alert">年度を取得できませんでした。</p>;
  }
  if (years.length === 0) {
    return <p className="text-muted-foreground">この科目の問題は準備中です</p>;
  }
  return (
    <ul className="flex flex-col gap-2">
      {years.map((y) => (
        <li key={y.year}>
          <Link
            href={`/exam1/${subjectId}/${y.year}`}
            prefetch
            className="flex min-h-11 items-center justify-between gap-2 rounded-lg border border-border bg-card px-4 text-base font-medium text-primary"
          >
            <span>{y.yearLabel}</span>
            <span className="text-sm font-normal text-muted-foreground">
              {y.questionCount}問
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

/** 科目と年度の一覧はサーバーで取得済みのものを props で受け取る（読み込み待ちなし）。 */
export function Exam1Select({
  subjects,
  yearsBySubject,
  initialSubjectId = null,
}: {
  subjects: Subject[];
  yearsBySubject: Record<number, YearSummary[] | null>;
  initialSubjectId?: number | null;
}) {
  const [subjectId, setSubjectId] = useState<number | null>(initialSubjectId);

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-8 px-4 py-8 sm:px-6 sm:py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">中小企業診断士試験対策 1次試験</p>
        <h1 className="text-2xl font-bold">過去問を解く</h1>
        <p className="text-muted-foreground">科目と年度を選んでください。</p>
      </header>

      <section className="flex flex-col gap-3">
        <h2 className="font-semibold">科目</h2>
        <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
          {subjects.map((s) => {
            const selected = s.id === subjectId;
            return (
              <li key={s.id}>
                <button
                  type="button"
                  aria-pressed={selected}
                  onClick={() => setSubjectId(s.id)}
                  className="w-full text-left"
                >
                  <Card
                    size="sm"
                    className={cn("min-h-11", selected && "ring-2 ring-primary")}
                  >
                    <CardContent className="flex min-h-11 items-center">
                      <span className={cn(selected && "font-bold")}>
                        {s.name}
                      </span>
                    </CardContent>
                  </Card>
                </button>
              </li>
            );
          })}
        </ul>
      </section>

      {subjectId !== null && (
        <section className="flex flex-col gap-3">
          <h2 className="font-semibold">年度</h2>
          <YearList
            key={subjectId}
            subjectId={subjectId}
            years={yearsBySubject[subjectId]}
          />
        </section>
      )}
    </main>
  );
}
