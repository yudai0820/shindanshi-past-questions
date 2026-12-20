import { rethrowDuringBuild } from "@/lib/dataSource";
import { getSubjects, getYearsBySubject } from "../exam1/server";
import { getCases } from "../exam2/server";
import { HomeSelector } from "./HomeSelector";

// トップの科目・事例と年度をサーバーで取得（ビルド時にキャッシュ）して props で渡す
export async function HomeLoader() {
  let data;
  try {
    const subjects = await getSubjects();
    const [yearsBySubject, cases] = await Promise.all([getYearsBySubject(subjects), getCases()]);
    data = { subjects, yearsBySubject, cases };
  } catch (err) {
    rethrowDuringBuild(err);
    return (
      <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
    );
  }
  return (
    <HomeSelector
      subjects={data.subjects}
      yearsBySubject={data.yearsBySubject}
      cases={data.cases}
    />
  );
}
