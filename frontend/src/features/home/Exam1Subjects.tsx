import { SubjectGrid } from "../exam1/Exam1Select";
import { getSubjects, getYearsBySubject } from "../exam1/server";

// トップの1次の科目カード（1次の科目選択と同じ2列のカード）。サーバーで取得済み（キャッシュ）の HTML として返す
export async function Exam1Subjects() {
  let data;
  try {
    const subjects = await getSubjects();
    data = { subjects, yearsBySubject: await getYearsBySubject(subjects) };
  } catch {
    return (
      <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
    );
  }
  return <SubjectGrid subjects={data.subjects} yearsBySubject={data.yearsBySubject} />;
}
