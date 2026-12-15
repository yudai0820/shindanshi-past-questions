import { Suspense } from "react";
import { notFound } from "next/navigation";
import { ReviewLoader } from "@/features/me/ReviewLoader";

async function Review({
  params,
}: {
  params: PageProps<"/me/review/[subjectId]">["params"];
}) {
  const { subjectId } = await params;
  // 数字だけの文字列のみ受け付ける
  if (!/^\d+$/.test(subjectId)) notFound();
  return <ReviewLoader subjectId={Number(subjectId)} />;
}

export default function ReviewPage({
  params,
}: PageProps<"/me/review/[subjectId]">) {
  return (
    <Suspense fallback={null}>
      <Review params={params} />
    </Suspense>
  );
}
