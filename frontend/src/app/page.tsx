import { ApiHealth } from "@/components/ApiHealth";

const SUBJECTS = [
  "経済学・経済政策",
  "財務・会計",
  "企業経営理論",
  "運営管理",
  "経営法務",
  "経営情報システム",
  "中小企業経営・政策",
];

export default function Home() {
  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-8 px-6 py-12">
      <header className="flex flex-col gap-2">
        <p className="text-sm text-zinc-500">中小企業診断士 第1次試験</p>
        <h1 className="text-2xl font-bold">過去問トレーニング</h1>
        <p className="text-zinc-600">
          科目・年度を選んで過去問を解き、間違えた問題を効率よく復習できます。
        </p>
      </header>

      <section className="flex flex-col gap-3">
        <h2 className="font-semibold">科目</h2>
        <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
          {SUBJECTS.map((name) => (
            <li
              key={name}
              className="rounded-lg border border-zinc-200 px-4 py-3 text-zinc-400"
            >
              {name}
              <span className="ml-2 text-xs">（準備中）</span>
            </li>
          ))}
        </ul>
      </section>

      <ApiHealth />
    </main>
  );
}
