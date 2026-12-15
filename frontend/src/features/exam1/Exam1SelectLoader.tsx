import { Exam1Select } from "./Exam1Select";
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
      initialSubjectId={subjectId}
    />
  );
}
