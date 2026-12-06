import { Suspense } from "react";
import { notFound } from "next/navigation";
import { Exam1Practice } from "@/features/exam1/Exam1Practice";
import { getExam1Session } from "@/features/exam1/get-session";

async function PracticeLoader({
  params,
}: {
  params: PageProps<"/exam1/[subjectId]/[year]">["params"];
}) {
  const { subjectId, year } = await params;
  // 数字だけの文字列のみ受け付ける
  if (!/^\d+$/.test(subjectId) || !/^\d+$/.test(year)) notFound();
  const session = getExam1Session(Number(subjectId), Number(year));
  if (!session) notFound();
  return <Exam1Practice session={session} />;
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
