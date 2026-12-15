import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { Exam1Select } from "@/features/exam1/Exam1Select";
import { getSubjects, getYearsBySubject } from "@/features/exam1/server";
import { parseSubjectParam } from "@/features/home/subjectCards";

async function Exam1Content({
  searchParams,
}: {
  searchParams: Promise<{ subject?: string | string[] }>;
}) {
  const { subject } = await searchParams;
  // 科目・年度はサーバーで取得済み（キャッシュ）の状態で表示する
  let data;
  try {
    const subjects = await getSubjects();
    data = { subjects, yearsBySubject: await getYearsBySubject(subjects) };
  } catch {
    return (
      <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-8 sm:px-6 sm:py-12">
        <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
      </main>
    );
  }
  return (
    <Exam1Select
      subjects={data.subjects}
      yearsBySubject={data.yearsBySubject}
      initialSubjectId={parseSubjectParam(subject)}
    />
  );
}

export default function Exam1Page({
  searchParams,
}: {
  searchParams: Promise<{ subject?: string | string[] }>;
}) {
  return (
    <>
      <AppHeader />
      {/* searchParams は実行時の値のため Suspense で囲む。中身は取得済みデータなので待ちは出ない */}
      <Suspense fallback={null}>
        <Exam1Content searchParams={searchParams} />
      </Suspense>
    </>
  );
}
