import Link from "next/link";
import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { Exam1Subjects } from "@/features/home/Exam1Subjects";
import { ExamTabs } from "@/features/home/ExamTabs";
import { EXAM2_CASES, exam2CaseHref } from "@/features/home/subjectCards";

// トップ：1次の科目と2次の事例をそのまま並べ、1タップで問題に進めるようにする（スマホファースト）
export default function Home() {
  return (
    <>
      <AppHeader />
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col px-4 py-6">
        <ExamTabs
          exam1={
            <section className="flex flex-col gap-3">
              <h2 className="text-xl font-bold">科目を選ぶ</h2>
              {/* 科目はサーバーで取得（キャッシュ）して HTML に含める */}
              <Suspense fallback={null}>
                <Exam1Subjects />
              </Suspense>
            </section>
          }
          exam2={
            <section className="flex flex-col gap-3">
              <h2 className="text-xl font-bold">事例を選ぶ</h2>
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
            </section>
          }
        />
      </main>
    </>
  );
}
