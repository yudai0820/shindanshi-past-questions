import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { Exam1Select } from "@/features/exam1/Exam1Select";
import { parseSubjectParam } from "@/features/home/subjectCards";

async function Exam1Content({
  searchParams,
}: {
  searchParams: Promise<{ subject?: string | string[] }>;
}) {
  const { subject } = await searchParams;
  return <Exam1Select initialSubjectId={parseSubjectParam(subject)} />;
}

export default function Exam1Page({
  searchParams,
}: {
  searchParams: Promise<{ subject?: string | string[] }>;
}) {
  return (
    <>
      <AppHeader />
      <Suspense
        fallback={
          <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-8 sm:px-6 sm:py-12">
            <p role="status" className="text-muted-foreground">
              読み込み中です…
            </p>
          </main>
        }
      >
        <Exam1Content searchParams={searchParams} />
      </Suspense>
    </>
  );
}
