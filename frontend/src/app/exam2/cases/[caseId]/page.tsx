import { Suspense } from "react";
import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { Exam2CaseLoader } from "@/features/exam2/Exam2CaseLoader";
import { getCaseParams } from "@/features/exam2/server";

// すべての事例をビルド時に静的生成する
export async function generateStaticParams() {
  return getCaseParams();
}

async function CaseLoader({
  params,
}: {
  params: PageProps<"/exam2/cases/[caseId]">["params"];
}) {
  const { caseId } = await params;
  // UUID の形式だけ受け付ける。存在しない事例は 404
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(caseId)) {
    notFound();
  }
  return <Exam2CaseLoader caseId={caseId.toLowerCase()} />;
}

export default function Exam2CasePage({
  params,
}: PageProps<"/exam2/cases/[caseId]">) {
  return (
    <div className="flex flex-1 flex-col">
      <Suspense fallback={null}>
        <AppHeader />
      </Suspense>
      <Suspense fallback={null}>
        <CaseLoader params={params} />
      </Suspense>
    </div>
  );
}
