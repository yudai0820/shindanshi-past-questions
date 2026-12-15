import Link from "next/link";
import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Exam1Subjects } from "@/features/home/Exam1Subjects";
import { EXAM2_CASES } from "@/features/home/subjectCards";

export default function Home() {
  return (
    <>
      <AppHeader />
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-8 px-4 py-8 sm:px-6 sm:py-12">
        <header className="flex flex-col gap-2">
          <h1 className="text-2xl font-bold">中小企業診断士試験対策</h1>
          <p className="text-muted-foreground">
            1次試験は過去問を科目・年度ごとに演習し、2次試験は記述解答を AI が採点します。
          </p>
        </header>

        <section className="flex flex-col gap-3">
          <h2 className="font-semibold">1次試験（過去問の演習）</h2>
          {/* 科目はサーバーで取得（キャッシュ）して HTML に含める */}
          <Suspense fallback={null}>
            <Exam1Subjects />
          </Suspense>
        </section>

        <section className="flex flex-col gap-3">
          <h2 className="font-semibold">2次試験（記述解答の AI 採点）</h2>
          <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
            {EXAM2_CASES.map((name) => (
              <li key={name}>
                <Card size="sm" className="min-h-11" aria-disabled="true">
                  <CardContent className="flex min-h-11 items-center justify-between gap-2">
                    <span className="text-muted-foreground">{name}</span>
                    <Badge variant="secondary">準備中</Badge>
                  </CardContent>
                </Card>
              </li>
            ))}
          </ul>
        </section>

        <section className="flex flex-col gap-3">
          <h2 className="font-semibold">学習履歴</h2>
          <Link
            href="/me"
            className="flex min-h-11 items-center rounded-lg border border-border bg-card px-4 text-base font-medium text-primary"
          >
            学習履歴を見る
          </Link>
        </section>
      </main>
    </>
  );
}
