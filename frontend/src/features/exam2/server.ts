// 2次の事例をサーバー（サーバーコンポーネント）で取得する関数はここにまとめる。
// 事例・与件文・設問は変わらないデータなので、ビルド時に全ページを静的に生成（SSG）する。
// 取得元の切り替えは lib/dataSource.ts（1次の server.ts と同じ）。与件文・設問はログに出さない。
import "server-only";
import { cacheLife } from "next/cache";
import { BackendError } from "@/lib/backend";
import { fetchStaticJSON } from "@/lib/dataSource";
import {
  sortCases,
  toCaseData,
  toCaseSummary,
  type ApiCaseDetail,
  type ApiCaseSummary,
} from "./convert";
import type { CaseData, CaseSummary } from "./types";

// 取得に失敗したときは例外になり、キャッシュされず、ビルドも失敗する
async function cachedGet<T>(path: string): Promise<T | null> {
  "use cache";
  cacheLife("max");
  return fetchStaticJSON<T>(path, process.env);
}

export async function getCases(): Promise<CaseSummary[]> {
  const data = await cachedGet<{ cases: ApiCaseSummary[] }>("/api/cases");
  if (data === null) throw new BackendError("事例を取得できませんでした");
  return sortCases(data.cases.map(toCaseSummary));
}

/** 事例の与件文と設問。存在しない事例は null。 */
export async function getCase(caseId: string): Promise<CaseData | null> {
  const data = await cachedGet<ApiCaseDetail>(`/api/cases/${caseId}`);
  if (!data) return null;
  return toCaseData(data);
}

/** ビルド時に生成する事例（generateStaticParams 用） */
export async function getCaseParams(): Promise<{ caseId: string }[]> {
  const cases = await getCases();
  return cases.map((c) => ({ caseId: c.id }));
}
