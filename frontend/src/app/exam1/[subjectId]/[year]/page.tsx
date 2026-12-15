import { Suspense } from "react";
import { notFound } from "next/navigation";
import { Exam1PracticeLoader } from "@/features/exam1/Exam1PracticeLoader";

async function PracticeLoader({
  params,
}: {
  params: PageProps<"/exam1/[subjectId]/[year]">["params"];
}) {
  const { subjectId, year } = await params;
  // 数字だけの文字列のみ受け付ける
  if (!/^\d+$/.test(subjectId) || !/^\d+$/.test(year)) notFound();
  // 問題はブラウザから API で取得する（存在しない科目・年度は 404）
  return (
    <Exam1PracticeLoader subjectId={Number(subjectId)} year={Number(year)} />
  );
}

export default function Exam1PracticePage({
  params,
}: PageProps<"/exam1/[subjectId]/[year]">) {
  return (
    <Suspense fallback={null}>
      <PracticeLoader params={params} />
    </Suspense>
  );
}
