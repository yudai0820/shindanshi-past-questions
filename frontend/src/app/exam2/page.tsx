import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { parseCaseParam } from "@/features/exam2/convert";
import { Exam2Select } from "@/features/exam2/Exam2Select";

async function Exam2Content({
  searchParams,
}: {
  searchParams: Promise<{ case?: string | string[] }>;
}) {
  const { case: caseParam } = await searchParams;
  return <Exam2Select initialCaseNumber={parseCaseParam(caseParam)} />;
}

export default function Exam2Page({
  searchParams,
}: {
  searchParams: Promise<{ case?: string | string[] }>;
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
        <Exam2Content searchParams={searchParams} />
      </Suspense>
    </>
  );
}
