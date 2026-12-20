import Link from "next/link";
import { EXAM2_CASES } from "@/features/home/subjectCards";
import { CaseGrid } from "./CaseGrid";
import { caseName } from "./convert";
import { casesByNumber } from "./select";
import type { CaseSummary } from "./types";

// スマホファースト：事例の一覧（/exam2）と年度の一覧（/exam2/[caseNumber]）を別の画面にする（1次と同じ構成）。
export function Exam2CaseSelect() {
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
      <h1 className="text-xl font-bold">2次試験　事例を選ぶ</h1>
      <CaseGrid />
    </main>
  );
}

// 選んだ事例の年度だけを並べる（ビルド時に静的生成）
export function Exam2YearSelect({
  caseNumber,
  cases,
}: {
  caseNumber: number;
  cases: CaseSummary[];
}) {
  const theme = EXAM2_CASES[caseNumber - 1]?.theme;
  const years = casesByNumber(cases, caseNumber);
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
      <header className="flex flex-col gap-1">
        <Link
          href="/exam2"
          className="flex min-h-11 items-center text-sm font-medium text-primary"
        >
          ‹ 事例を選び直す
        </Link>
        <div className="flex items-baseline gap-2">
          <h1 className="text-xl font-bold">{caseName(caseNumber)}</h1>
          {theme && <span className="text-sm text-muted-foreground">{theme}</span>}
        </div>
        <p className="text-sm text-muted-foreground">年度を選んでください</p>
      </header>
      {years.length === 0 ? (
        <p className="text-muted-foreground">この事例は準備中です</p>
      ) : (
        <ul className="flex flex-col gap-2">
          {years.map((c) => (
            <li key={c.id}>
              <Link
                href={`/exam2/cases/${c.id}`}
                prefetch
                className="flex min-h-14 items-center justify-between gap-2 rounded-xl border border-border bg-card px-4 text-base font-bold text-foreground active:bg-accent"
              >
                <span>{c.yearLabel}</span>
                <span className="text-sm font-normal text-muted-foreground">›</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
