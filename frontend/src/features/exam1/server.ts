// 1次の過去問をサーバー（サーバーコンポーネント）で取得する関数はここにまとめる。
// 科目・年度・問題は変わらないデータなので、取得結果を約 1 時間キャッシュする。
// Basic 認証の値を扱うため、クライアントからは import できない。問題文はログに出さない。
import "server-only";
import { cacheLife } from "next/cache";
import { connection } from "next/server";
import { fetchBackendJSON, type BackendEnv } from "@/lib/backend";
import {
  toSubject,
  toYearSummary,
  type ApiQuestion,
  type ApiSubject,
  type ApiYear,
} from "./convert";
import { buildExam1Session } from "./session";
import type { Exam1Session, Subject, YearSummary } from "./types";

function env(): BackendEnv {
  return {
    BACKEND_URL: process.env.BACKEND_URL,
    BASIC_AUTH_USER: process.env.BASIC_AUTH_USER,
    BASIC_AUTH_PASSWORD: process.env.BASIC_AUTH_PASSWORD,
  };
}

// 取得に失敗したときは例外になり、キャッシュされない
async function cachedGet<T>(path: string): Promise<T | null> {
  "use cache";
  cacheLife("hours");
  return fetchBackendJSON<T>(path, env());
}

export async function getSubjects(): Promise<Subject[]> {
  // ビルド時は backend に繋がらないため、取得はリクエスト時から始める（失敗した表示を焼き込まない）
  await connection();
  const data = await cachedGet<{ subjects: ApiSubject[] }>("/api/subjects");
  return (data?.subjects ?? []).map(toSubject);
}

/** 科目の年度一覧。科目が存在しなければ null。 */
export async function getYears(
  subjectId: number,
): Promise<YearSummary[] | null> {
  await connection();
  const data = await cachedGet<{ years: ApiYear[] }>(
    `/api/subjects/${subjectId}/years`,
  );
  return data ? data.years.map(toYearSummary) : null;
}

/** 全科目の年度一覧（科目 ID → 年度一覧）。1科目の取得失敗は null（準備中扱い）にする。 */
export async function getYearsBySubject(
  subjects: Subject[],
): Promise<Record<number, YearSummary[] | null>> {
  const entries = await Promise.all(
    subjects.map(async (s) => {
      try {
        return [s.id, await getYears(s.id)] as const;
      } catch {
        return [s.id, null] as const;
      }
    }),
  );
  return Object.fromEntries(entries);
}

/** 問題演習の問題セット。存在しない科目・年度は null。 */
export async function getExam1Session(
  subjectId: number,
  year: number,
): Promise<Exam1Session | null> {
  await connection();
  const [subjects, data] = await Promise.all([
    getSubjects(),
    cachedGet<{ questions: ApiQuestion[] }>(
      `/api/subjects/${subjectId}/years/${year}/questions`,
    ),
  ]);
  return buildExam1Session(subjects, data, subjectId, year);
}
