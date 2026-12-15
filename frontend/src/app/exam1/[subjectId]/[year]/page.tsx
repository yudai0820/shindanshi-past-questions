import Link from "next/link";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { Exam1Practice } from "@/features/exam1/Exam1Practice";
import { getExam1Session, getYearParams } from "@/features/exam1/server";
import { cn } from "@/lib/utils";
import { rethrowDuringBuild } from "@/lib/dataSource";

// すべての科目×年度をビルド時に静的生成する
export async function generateStaticParams() {
  return getYearParams();
}

async function Practice({
  params,
}: {
  params: PageProps<"/exam1/[subjectId]/[year]">["params"];
}) {
  const { subjectId, year } = await params;
  // 正の整数（9桁まで）の文字列のみ受け付ける
  if (!/^[1-9][0-9]{0,8}$/.test(subjectId) || !/^[1-9][0-9]{0,8}$/.test(year)) notFound();

  // 問題はサーバーで取得（キャッシュ）して props で渡す。存在しない科目・年度は 404
  let session;
  try {
    session = await getExam1Session(Number(subjectId), Number(year));
  } catch (err) {
    rethrowDuringBuild(err);
    return (
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 py-6">
        <p role="alert">問題を取得できませんでした。時間をおいてやり直してください。</p>
        <Link href="/exam1" className={cn(buttonVariants({ size: "lg" }))}>
          科目・年度の選択へ戻る
        </Link>
      </main>
    );
  }
  if (session === null || session.questions.length === 0) notFound();
  return <Exam1Practice session={session} />;
}

export default function Exam1PracticePage({
  params,
}: PageProps<"/exam1/[subjectId]/[year]">) {
  return (
    <Suspense fallback={null}>
      <Practice params={params} />
    </Suspense>
  );
}
