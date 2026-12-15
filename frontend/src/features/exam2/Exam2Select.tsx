import Link from "next/link";
import { caseName } from "./convert";
import { casesByNumber } from "./select";
import type { CaseSummary } from "./types";

const CASE_NUMBERS = [1, 2, 3, 4];

// 事例ごとに年度の一覧を並べる（ビルド時に静的生成。選択状態を持たないので 1 タップで進める）。
// トップの事例カードは /exam2#case-N でその事例の位置へ移動する。
export function Exam2Select({ cases }: { cases: CaseSummary[] }) {
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-6 px-4 py-6">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">中小企業診断士試験対策 2次試験</p>
        <h1 className="text-2xl font-bold">事例を解く</h1>
        <p className="text-muted-foreground">事例と年度を選んでください。</p>
      </header>

      {CASE_NUMBERS.map((n) => (
        <section key={n} id={`case-${n}`} className="flex scroll-mt-4 flex-col gap-3">
          <h2 className="font-semibold">{caseName(n)}</h2>
          <YearList cases={casesByNumber(cases, n)} />
        </section>
      ))}
    </main>
  );
}

function YearList({ cases }: { cases: CaseSummary[] }) {
  if (cases.length === 0) {
    return <p className="text-muted-foreground">この事例は準備中です</p>;
  }
  return (
    <ul className="flex flex-col gap-2">
      {cases.map((c) => (
        <li key={c.id}>
          <Link
            href={`/exam2/cases/${c.id}`}
            prefetch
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
