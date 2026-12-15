import { Exam1Select } from "./Exam1Select";
import { rethrowDuringBuild } from "@/lib/dataSource";
import { getSubjects, getYearsBySubject } from "./server";

/** 科目・年度をサーバーで取得（キャッシュ）して選択画面に渡す。 */
export async function Exam1SelectLoader({
  subjectId,
}: {
  subjectId: number | null;
}) {
  let data;
  try {
    const subjects = await getSubjects();
    data = { subjects, yearsBySubject: await getYearsBySubject(subjects) };
  } catch (err) {
    rethrowDuringBuild(err);
    return (
      <main className="mx-auto w-full max-w-md flex-1 px-4 py-6">
        <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
      </main>
    );
  }
  return (
    <Exam1Select
      subjects={data.subjects}
      yearsBySubject={data.yearsBySubject}
      initialSubjectId={subjectId}
    />
  );
}
