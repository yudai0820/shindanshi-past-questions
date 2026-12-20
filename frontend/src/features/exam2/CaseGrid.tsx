import Link from "next/link";
import { EXAM2_CASES, exam2CaseHref } from "@/features/home/subjectCards";

// 2次の事例カード（2列）。トップと /exam2 で共通。押すとその事例の年度一覧へ進む
export function CaseGrid() {
  return (
    <ul className="grid grid-cols-2 gap-3">
      {EXAM2_CASES.map((c, i) => (
        <li key={c.name}>
          <Link
            href={exam2CaseHref(i)}
            prefetch
            className="flex h-full min-h-24 flex-col justify-between gap-2 rounded-xl border border-border bg-card p-3 active:bg-accent"
          >
            <span className="text-base font-bold text-foreground">{c.name}</span>
            <span className="text-xs text-muted-foreground">{c.theme}</span>
          </Link>
        </li>
      ))}
    </ul>
  );
}
