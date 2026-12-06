import Link from "next/link";
import { ApiHealth } from "@/components/ApiHealth";
import { AppHeader } from "@/components/AppHeader";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";

const SUBJECTS = [
  "経済学・経済政策",
  "財務・会計",
  "企業経営理論",
  "運営管理",
  "経営法務",
  "経営情報システム",
  "中小企業経営・政策",
];

const SAMPLES = [
  { href: "/exam1/3/2025", label: "1次：問題演習のサンプル" },
  { href: "/exam2/cases/sample", label: "2次：解答画面のサンプル" },
];

export default function Home() {
  return (
    <>
    <AppHeader />
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-8 px-4 py-8 sm:px-6 sm:py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-muted-foreground">中小企業診断士 第1次試験</p>
        <h1 className="text-2xl font-bold">過去問トレーニング</h1>
        <p className="text-muted-foreground">
          科目・年度を選んで過去問を解き、間違えた問題を効率よく復習できます。
        </p>
      </header>

      <section className="flex flex-col gap-3">
        <h2 className="font-semibold">科目</h2>
        <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
          {SUBJECTS.map((name) => (
            <li key={name}>
              <Card size="sm">
                <CardContent className="flex items-center justify-between gap-2">
                  <span className="text-muted-foreground">{name}</span>
                  <Badge variant="secondary">準備中</Badge>
                </CardContent>
              </Card>
            </li>
          ))}
        </ul>
      </section>

      <section className="flex flex-col gap-3">
        <h2 className="font-semibold">サンプルを試す</h2>
        <ul className="flex flex-col gap-2">
          {SAMPLES.map((s) => (
            <li key={s.href}>
              <Link
                href={s.href}
                className="flex min-h-11 items-center rounded-lg border border-border bg-card px-4 text-base font-medium text-primary"
              >
                {s.label}
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <ApiHealth />
    </main>
    </>
  );
}
