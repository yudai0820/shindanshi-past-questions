"use client";

import Link from "next/link";
import { useState } from "react";
import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";
import { useLoad } from "../exam1/useLoad";
import { getCases } from "./api";
import { caseName } from "./convert";
import { casesByNumber } from "./select";

const CASE_NUMBERS = [1, 2, 3, 4];

export function Exam2Select({
  initialCaseNumber = null,
}: {
  initialCaseNumber?: number | null;
}) {
  const [number, setNumber] = useState<number | null>(initialCaseNumber);
  const state = useLoad("cases", getCases);

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-8 px-4 py-8 sm:px-6 sm:py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">中小企業診断士試験対策 2次試験</p>
        <h1 className="text-2xl font-bold">事例を解く</h1>
        <p className="text-muted-foreground">事例と年度を選んでください。</p>
      </header>

      <section className="flex flex-col gap-3">
        <h2 className="font-semibold">事例</h2>
        <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
          {CASE_NUMBERS.map((n) => {
            const selected = n === number;
            return (
              <li key={n}>
                <button
                  type="button"
                  aria-pressed={selected}
                  onClick={() => setNumber(n)}
                  className="w-full text-left"
                >
                  <Card size="sm" className={cn("min-h-11", selected && "ring-2 ring-primary")}>
                    <CardContent className="flex min-h-11 items-center">
                      <span className={cn(selected && "font-bold")}>{caseName(n)}</span>
                    </CardContent>
                  </Card>
                </button>
              </li>
            );
          })}
        </ul>
      </section>

      {number !== null && (
        <section className="flex flex-col gap-3">
          <h2 className="font-semibold">年度</h2>
          {state.status === "loading" && (
            <p role="status" className="text-muted-foreground">
              読み込み中です…
            </p>
          )}
          {state.status === "error" && (
            <p role="alert">事例を取得できませんでした。時間をおいてやり直してください。</p>
          )}
          {state.status === "done" && <YearList cases={casesByNumber(state.data, number)} />}
        </section>
      )}
    </main>
  );
}

function YearList({ cases }: { cases: ReturnType<typeof casesByNumber> }) {
  if (cases.length === 0) {
    return <p className="text-muted-foreground">この事例は準備中です</p>;
  }
  return (
    <ul className="flex flex-col gap-2">
      {cases.map((c) => (
        <li key={c.id}>
          <Link
            href={`/exam2/cases/${c.id}`}
            className="flex min-h-11 items-center justify-between gap-2 rounded-lg border border-border bg-card px-4 text-base font-medium text-primary"
          >
            <span>{c.yearLabel}</span>
            <span className="text-sm font-normal text-muted-foreground">{c.name}</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
