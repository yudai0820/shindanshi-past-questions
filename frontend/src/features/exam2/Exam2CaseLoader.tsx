import Link from "next/link";
import { notFound } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";
import { rethrowDuringBuild } from "@/lib/dataSource";
import { Exam2Workspace } from "./Exam2Workspace";
import { getCase } from "./server";

/** 事例の与件文と設問をサーバーで取得（ビルド時に静的生成）して画面に渡す。存在しなければ 404。 */
export async function Exam2CaseLoader({ caseId }: { caseId: string }) {
  let data;
  try {
    data = await getCase(caseId);
  } catch (err) {
    rethrowDuringBuild(err);
    return (
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
        <p role="alert">事例を取得できませんでした。時間をおいてやり直してください。</p>
        <Link href="/exam2" className={cn(buttonVariants({ size: "lg" }))}>
          事例の選択へ戻る
        </Link>
      </main>
    );
  }
  if (data === null || data.questions.length === 0) notFound();
  return <Exam2Workspace data={data} />;
}
