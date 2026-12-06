import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { Exam2Workspace } from "@/features/exam2/Exam2Workspace";
import { SAMPLE_CASE } from "@/features/exam2/sample-data";

// この Issue ではサンプルの事例だけを静的に生成する
export function generateStaticParams() {
  return [{ caseId: SAMPLE_CASE.id }];
}

export default async function Exam2CasePage({
  params,
}: PageProps<"/exam2/cases/[caseId]">) {
  const { caseId } = await params;
  if (caseId !== SAMPLE_CASE.id) notFound();
  return (
    <div className="flex flex-1 flex-col lg:h-dvh lg:overflow-hidden">
      <AppHeader />
      <Exam2Workspace data={SAMPLE_CASE} />
    </div>
  );
}
