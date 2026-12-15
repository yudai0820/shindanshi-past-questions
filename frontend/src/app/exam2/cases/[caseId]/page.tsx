import { Suspense } from "react";
import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { Exam2CaseLoader } from "@/features/exam2/Exam2CaseLoader";

async function CaseLoader({
  params,
}: {
  params: PageProps<"/exam2/cases/[caseId]">["params"];
}) {
  const { caseId } = await params;
  // UUID の形式だけ受け付ける。事例はブラウザから API で取得する（存在しなければ 404）
  if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(caseId)) {
    notFound();
  }
  return <Exam2CaseLoader caseId={caseId.toLowerCase()} />;
}

export default function Exam2CasePage({
  params,
}: PageProps<"/exam2/cases/[caseId]">) {
  return (
    <div className="flex flex-1 flex-col lg:h-dvh lg:overflow-hidden">
      <Suspense fallback={null}>
        <AppHeader />
      </Suspense>
      <Suspense fallback={null}>
        <CaseLoader params={params} />
      </Suspense>
    </div>
  );
}
