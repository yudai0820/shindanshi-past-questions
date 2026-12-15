import { Suspense } from "react";
import { notFound } from "next/navigation";
import { AppHeader } from "@/components/AppHeader";
import { EssayHistoryDetailView } from "@/features/me/EssayHistoryDetail";

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

async function Detail({ params }: { params: PageProps<"/me/essay/[id]">["params"] }) {
  const { id } = await params;
  if (!UUID.test(id)) notFound();
  return <EssayHistoryDetailView id={id} />;
}

export default function EssayHistoryPage({ params }: PageProps<"/me/essay/[id]">) {
  return (
    <Suspense fallback={null}>
      <AppHeader />
      <Detail params={params} />
    </Suspense>
  );
}
