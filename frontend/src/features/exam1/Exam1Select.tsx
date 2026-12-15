"use client";

import Link from "next/link";
import { useState } from "react";
import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { DESKTOP_QUERY, findSubject, mobileView } from "./selection";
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

/**
 * 科目と年度の一覧はサーバーで取得済みのものを props で受け取る（読み込み待ちなし）。
 * スマホ：科目一覧（/exam1）と年度一覧（/exam1/[subjectId]）を別の画面として見せる。
 * PC：左に科目、右に年度の2列。科目を押すと右側が切り替わる。
 */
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
  const view = mobileView(initialSubjectId);
  const selected = findSubject(subjects, subjectId);
  const routeSubject = findSubject(subjects, initialSubjectId);

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 py-8 sm:px-6 sm:py-12 md:max-w-4xl">
      {view === "years" ? (
        <header className="flex flex-col gap-1 md:hidden">
          <Link
            href="/exam1"
            className="flex min-h-11 items-center text-sm font-medium text-primary"
          >
            ← 科目を選び直す
          </Link>
          <h1 className="text-2xl font-bold">{routeSubject?.name ?? "年度"}</h1>
        </header>
      ) : null}
      <header
        className={cn(
          "flex flex-col gap-2",
          view === "years" && "hidden md:flex",
        )}
      >
        <p className="text-sm text-muted-foreground">中小企業診断士試験対策 1次試験</p>
        <h1 className="text-2xl font-bold">過去問を解く</h1>
        <p className="text-muted-foreground">科目と年度を選んでください。</p>
      </header>

      <div className="grid grid-cols-1 gap-8 md:grid-cols-2">
        <section
          className={cn(
            "flex flex-col gap-3",
            view === "years" && "hidden md:flex",
          )}
        >
          <h2 className="font-semibold">科目</h2>
          <ul className="flex flex-col gap-2">
            {subjects.map((s) => {
              const isSelected = s.id === subjectId;
              return (
                <li key={s.id}>
                  <Link
                    href={`/exam1/${s.id}`}
                    aria-current={isSelected ? "true" : undefined}
                    onClick={(e) => {
                      // PC では画面遷移せず、右側の年度を切り替える
                      if (window.matchMedia(DESKTOP_QUERY).matches) {
                        e.preventDefault();
                        setSubjectId(s.id);
                      }
                    }}
                    className="block"
                  >
                    <Card
                      size="sm"
                      className={cn("min-h-11", isSelected && "md:ring-2 md:ring-primary")}
                    >
                      <CardContent className="flex min-h-11 items-center">
                        <span
                          className={cn(
                            "text-primary",
                            isSelected ? "font-bold" : "font-medium",
                          )}
                        >
                          {s.name}
                        </span>
                      </CardContent>
                    </Card>
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>

        <section
          className={cn(
            "flex flex-col gap-3",
            view === "subjects" && "hidden md:flex",
          )}
        >
          <h2 className="font-semibold">
            年度{selected ? `（${selected.name}）` : ""}
          </h2>
          {selected ? (
            <YearList
              key={selected.id}
              subjectId={selected.id}
              years={yearsBySubject[selected.id]}
            />
          ) : (
            <p className="text-muted-foreground">左の一覧から科目を選んでください</p>
          )}
        </section>
      </div>
    </main>
  );
}
