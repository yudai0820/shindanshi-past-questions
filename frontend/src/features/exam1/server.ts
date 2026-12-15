// 1次の過去問をサーバー（サーバーコンポーネント）で取得する関数はここにまとめる。
// 科目・年度・問題は変わらないデータなので、ビルド時に全ページを静的に生成（SSG）する。
// ビルド時は公開中の本番 API（またはダミー）、実行時は BACKEND_URL から取得する（切り替えは lib/dataSource.ts）。
// データの更新は再デプロイで反映するため、キャッシュの期限は長くする。
// Basic 認証の値を扱うため、クライアントからは import できない。問題文はログに出さない。
import "server-only";
import { cacheLife } from "next/cache";
import { BackendError } from "@/lib/backend";
import { fetchStaticJSON } from "@/lib/dataSource";
import {
  toSubject,
  toYearSummary,
  type ApiQuestion,
  type ApiSubject,
  type ApiYear,
} from "./convert";
import { buildExam1Session } from "./session";
import type { Exam1Session, Subject, YearSummary } from "./types";

// 取得に失敗したときは例外になり、キャッシュされず、ビルドも失敗する
async function cachedGet<T>(path: string): Promise<T | null> {
  "use cache";
  cacheLife("max");
  return fetchStaticJSON<T>(path, process.env);
}

export async function getSubjects(): Promise<Subject[]> {
  const data = await cachedGet<{ subjects: ApiSubject[] }>("/api/subjects");
  if (data === null) throw new BackendError("科目を取得できませんでした");
  return data.subjects.map(toSubject);
}

/** 科目の年度一覧。科目が存在しなければ null。 */
export async function getYears(
  subjectId: number,
): Promise<YearSummary[] | null> {
  const data = await cachedGet<{ years: ApiYear[] }>(
    `/api/subjects/${subjectId}/years`,
  );
  return data ? data.years.map(toYearSummary) : null;
}

/** 全科目の年度一覧（科目 ID → 年度一覧）。取得に失敗したら例外（ビルドも失敗させる）。 */
export async function getYearsBySubject(
  subjects: Subject[],
): Promise<Record<number, YearSummary[] | null>> {
  const entries = await Promise.all(
    subjects.map(async (s) => [s.id, await getYears(s.id)] as const),
  );
  return Object.fromEntries(entries);
}

/** 問題演習の問題セット。存在しない科目・年度は null。 */
export async function getExam1Session(
  subjectId: number,
  year: number,
): Promise<Exam1Session | null> {
  const [subjects, data] = await Promise.all([
    getSubjects(),
    cachedGet<{ questions: ApiQuestion[] }>(
      `/api/subjects/${subjectId}/years/${year}/questions`,
    ),
  ]);
  return buildExam1Session(subjects, data, subjectId, year);
}

/** ビルド時に生成する科目（generateStaticParams 用） */
export async function getSubjectParams(): Promise<{ subjectId: string }[]> {
  const subjects = await getSubjects();
  return subjects.map((s) => ({ subjectId: String(s.id) }));
}

/** ビルド時に生成する科目×年度（generateStaticParams 用） */
export async function getYearParams(): Promise<
  { subjectId: string; year: string }[]
> {
  const subjects = await getSubjects();
  const years = await getYearsBySubject(subjects);
  return subjects.flatMap((s) =>
    (years[s.id] ?? []).map((y) => ({
      subjectId: String(s.id),
      year: String(y.year),
    })),
  );
}
