import Link from "next/link";
import { notFound } from "next/navigation";
import { examFormatLabel, findSubject, isPreparing, totalQuestions } from "./selection";
import type { Subject, YearSummary } from "./types";

// スマホファースト：科目一覧（/exam1）と年度一覧（/exam1/[subjectId]）を別の画面にする。
// PC でも同じレイアウトを中央に表示する。科目と年度はサーバーで取得済みのものを受け取る。

export function SubjectGrid({
  subjects,
  yearsBySubject,
}: {
  subjects: Subject[];
  yearsBySubject: Record<number, YearSummary[] | null>;
}) {
  return (
    <ul className="grid grid-cols-2 gap-3">
      {subjects.map((s) => {
        const format = examFormatLabel(s.name);
        const preparing = isPreparing(yearsBySubject[s.id]);
        const total = totalQuestions(yearsBySubject[s.id]);
        return (
          <li key={s.id}>
            <Link
              href={`/exam1/${s.id}`}
              prefetch
              className="flex h-full min-h-28 flex-col justify-between gap-2 rounded-xl border border-border bg-card p-3 active:bg-accent"
            >
              <span className="text-base leading-snug font-bold text-foreground">
                {s.name}
              </span>
              <span className="flex flex-col gap-0.5">
                {format && (
                  <span className="text-xs text-muted-foreground">{format}</span>
                )}
                <span className="text-xs font-medium text-primary">
                  {preparing || total === null ? "準備中" : `収録 ${total}問`}
                </span>
              </span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}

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
            className="flex min-h-14 items-center justify-between gap-2 rounded-xl border border-border bg-card px-4 text-base font-bold text-foreground active:bg-accent"
          >
            <span>{y.yearLabel}</span>
            <span className="text-sm font-normal text-muted-foreground">
              {y.questionCount}問 ›
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export function Exam1Select({
  subjects,
  yearsBySubject,
  initialSubjectId = null,
}: {
  subjects: Subject[];
  yearsBySubject: Record<number, YearSummary[] | null>;
  initialSubjectId?: number | null;
}) {
  if (initialSubjectId === null) {
    return (
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
        <h1 className="text-xl font-bold">1次試験　科目を選ぶ</h1>
        <SubjectGrid subjects={subjects} yearsBySubject={yearsBySubject} />
      </main>
    );
  }

  const subject = findSubject(subjects, initialSubjectId);
  if (!subject) notFound();
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
      <header className="flex flex-col gap-1">
        <Link
          href="/exam1"
          className="flex min-h-11 items-center text-sm font-medium text-primary"
        >
          ‹ 科目を選び直す
        </Link>
        <h1 className="text-xl font-bold">{subject.name}</h1>
        <p className="text-sm text-muted-foreground">年度を選んでください</p>
      </header>
      <YearList subjectId={subject.id} years={yearsBySubject[subject.id]} />
    </main>
  );
}
