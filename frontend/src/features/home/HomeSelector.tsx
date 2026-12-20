"use client";

import Link from "next/link";
import { useLayoutEffect, useState } from "react";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { caseName } from "../exam2/convert";
import { casesByNumber } from "../exam2/select";
import type { CaseSummary } from "../exam2/types";
import { examFormatLabel, findSubject, isPreparing, totalQuestions } from "../exam1/selection";
import type { Subject, YearSummary } from "../exam1/types";
import { ExamTabs } from "./ExamTabs";
import { EXAM2_CASES } from "./subjectCards";
import {
  SHEET_CLOSED,
  closeSheet,
  isSheetOpen,
  isTargetSelected,
  openSheet,
  sheetOnHide,
  type YearSheetState,
} from "./yearSheet";

const cardClass =
  "flex h-full w-full flex-col justify-between gap-2 rounded-xl border border-border bg-card p-3 text-left active:bg-accent";
const yearRowClass =
  "flex min-h-14 items-center justify-between gap-2 rounded-xl border border-border bg-card px-4 text-base font-bold text-foreground active:bg-accent";

// トップの科目・事例カードと年度選択のボトムシート。
// 年度のデータはサーバーでビルド時に取得したものを props で受け取る（シートを開くときに取得しない）
export function HomeSelector({
  subjects,
  yearsBySubject,
  cases,
}: {
  subjects: Subject[];
  yearsBySubject: Record<number, YearSummary[] | null>;
  cases: CaseSummary[];
}) {
  const [sheet, setSheet] = useState<YearSheetState>(SHEET_CLOSED);
  const target = sheet.target;

  // 別の画面へ進んでトップが非表示になるとき、シートを閉じる（戻ったときに開いたままにしない）
  useLayoutEffect(() => {
    return () => setSheet(sheetOnHide);
  }, []);

  const exam1 = (
    <section className="flex flex-col gap-3">
      <h2 className="text-xl font-bold">科目を選ぶ</h2>
      <ul className="grid grid-cols-2 gap-3">
        {subjects.map((s) => {
          const format = examFormatLabel(s.name);
          const preparing = isPreparing(yearsBySubject[s.id]);
          const total = totalQuestions(yearsBySubject[s.id]);
          const selected = isTargetSelected(sheet, { kind: "exam1", subjectId: s.id });
          return (
            <li key={s.id}>
              <button
                type="button"
                aria-haspopup="dialog"
                aria-expanded={selected}
                onClick={() => setSheet(openSheet({ kind: "exam1", subjectId: s.id }))}
                className={cardClass + " min-h-28"}
              >
                <span className="text-base leading-snug font-bold text-foreground">{s.name}</span>
                <span className="flex flex-col gap-0.5">
                  {format && <span className="text-xs text-muted-foreground">{format}</span>}
                  <span className="text-xs font-medium text-primary">
                    {preparing || total === null ? "準備中" : `収録 ${total}問`}
                  </span>
                </span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );

  const exam2 = (
    <section className="flex flex-col gap-3">
      <h2 className="text-xl font-bold">事例を選ぶ</h2>
      <ul className="grid grid-cols-2 gap-3">
        {EXAM2_CASES.map((c, i) => {
          const selected = isTargetSelected(sheet, { kind: "exam2", caseNumber: i + 1 });
          return (
            <li key={c.name}>
              <button
                type="button"
                aria-haspopup="dialog"
                aria-expanded={selected}
                onClick={() => setSheet(openSheet({ kind: "exam2", caseNumber: i + 1 }))}
                className={cardClass + " min-h-24"}
              >
                <span className="text-base font-bold text-foreground">{c.name}</span>
                <span className="text-xs text-muted-foreground">{c.theme}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );

  return (
    <>
      <ExamTabs exam1={exam1} exam2={exam2} />
      <Sheet
        open={isSheetOpen(sheet)}
        onOpenChange={(open) => {
          if (!open) setSheet(closeSheet());
        }}
      >
        <SheetContent side="bottom" className="mx-auto max-h-[85dvh] max-w-md overflow-y-auto">
          {target?.kind === "exam1" && (
            <Exam1Years
              subject={findSubject(subjects, target.subjectId)}
              years={yearsBySubject[target.subjectId]}
            />
          )}
          {target?.kind === "exam2" && (
            <Exam2Years caseNumber={target.caseNumber} cases={cases} />
          )}
        </SheetContent>
      </Sheet>
    </>
  );
}

function Exam1Years({
  subject,
  years,
}: {
  subject: Subject | null;
  years: YearSummary[] | null | undefined;
}) {
  return (
    <>
      <SheetHeader>
        <SheetTitle className="text-xl font-bold">{subject?.name ?? "科目"}</SheetTitle>
        <SheetDescription>年度を選んでください</SheetDescription>
      </SheetHeader>
      <div className="px-4 pb-6">
        {!subject || !years ? (
          <p role="alert">年度を取得できませんでした。</p>
        ) : years.length === 0 ? (
          <p className="text-muted-foreground">この科目の問題は準備中です</p>
        ) : (
          <ul className="flex flex-col gap-2">
            {years.map((y) => (
              <li key={y.year}>
                <Link href={`/exam1/${subject.id}/${y.year}`} prefetch className={yearRowClass}>
                  <span>{y.yearLabel}</span>
                  <span className="text-sm font-normal text-muted-foreground">
                    {y.questionCount}問 ›
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </>
  );
}

function Exam2Years({ caseNumber, cases }: { caseNumber: number; cases: CaseSummary[] }) {
  const theme = EXAM2_CASES[caseNumber - 1]?.theme;
  const years = casesByNumber(cases, caseNumber);
  return (
    <>
      <SheetHeader>
        <SheetTitle className="flex items-baseline gap-2 text-xl font-bold">
          <span>{caseName(caseNumber)}</span>
          {theme && <span className="text-sm font-normal text-muted-foreground">{theme}</span>}
        </SheetTitle>
        <SheetDescription>年度を選んでください</SheetDescription>
      </SheetHeader>
      <div className="px-4 pb-6">
        {years.length === 0 ? (
          <p className="text-muted-foreground">この事例は準備中です</p>
        ) : (
          <ul className="flex flex-col gap-2">
            {years.map((c) => (
              <li key={c.id}>
                <Link href={`/exam2/cases/${c.id}`} prefetch className={yearRowClass}>
                  <span>{c.yearLabel}</span>
                  <span className="text-sm font-normal text-muted-foreground">›</span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </>
  );
}
