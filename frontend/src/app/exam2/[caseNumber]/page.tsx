import { Suspense } from "react";
import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { Exam2YearSelect } from "@/features/exam2/Exam2Select";
import { CASE_NUMBERS, parseCaseNumber } from "@/features/exam2/select";
import { getCases } from "@/features/exam2/server";

// 事例Ⅰ〜Ⅳの年度一覧をビルド時に静的生成する
export function generateStaticParams() {
  return CASE_NUMBERS.map((n) => ({ caseNumber: String(n) }));
}

async function Content({
  params,
}: {
  params: PageProps<"/exam2/[caseNumber]">["params"];
}) {
  const { caseNumber } = await params;
  const n = parseCaseNumber(caseNumber);
  if (n === null) notFound();
  // 事例の一覧はビルド時に取得する。取得に失敗したらビルドが失敗する
  const cases = await getCases();
  return <Exam2YearSelect caseNumber={n} cases={cases} />;
}

export default function Exam2CaseNumberPage({
  params,
}: PageProps<"/exam2/[caseNumber]">) {
  return (
    <>
      {/* usePathname は動的ルートでは実行時の値のため Suspense で囲む */}
      <Suspense fallback={null}>
        <AppHeader />
      </Suspense>
      <Suspense fallback={null}>
        <Content params={params} />
      </Suspense>
    </>
  );
}
