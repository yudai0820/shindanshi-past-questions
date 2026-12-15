import { Suspense } from "react";
import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { Exam1SelectLoader } from "@/features/exam1/Exam1SelectLoader";
import { getSubjectParams } from "@/features/exam1/server";

// すべての科目をビルド時に静的生成する
export async function generateStaticParams() {
  return getSubjectParams();
}

async function Content({
  params,
}: {
  params: PageProps<"/exam1/[subjectId]">["params"];
}) {
  const { subjectId } = await params;
  // 数字だけの文字列のみ受け付ける
  if (!/^[1-9][0-9]{0,8}$/.test(subjectId)) notFound();
  return <Exam1SelectLoader subjectId={Number(subjectId)} />;
}

export default function Exam1SubjectPage({
  params,
}: PageProps<"/exam1/[subjectId]">) {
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
