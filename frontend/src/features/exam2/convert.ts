// API のレスポンスを画面用の型に変換する（UI から独立した純粋関数）。
import { yearLabel } from "../exam1/convert";
import type { CaseData, CaseSummary, Question } from "./types";

export type ApiCaseSummary = {
  id: string;
  year: number;
  number: number;
  title: string;
};

export type ApiCaseQuestion = {
  id: string;
  number: number;
  sub_number: number | null;
  body: string;
  char_limit: number;
  points: number;
};

export type ApiCaseDetail = ApiCaseSummary & {
  body: string;
  questions: ApiCaseQuestion[];
};

const NUMERALS = ["Ⅰ", "Ⅱ", "Ⅲ", "Ⅳ"];

/** 事例番号の表示名。例：1 → 事例Ⅰ */
export function caseName(number: number): string {
  return `事例${NUMERALS[number - 1] ?? number}`;
}

/** 設問の表示名。小問があれば「第1問（設問2）」、なければ「第1問」。 */
export function questionLabel(number: number, subNumber: number | null): string {
  return subNumber === null
    ? `第${number}問`
    : `第${number}問（設問${subNumber}）`;
}

export function toCaseSummary(c: ApiCaseSummary): CaseSummary {
  return {
    id: c.id,
    year: c.year,
    yearLabel: yearLabel(c.year),
    number: c.number,
    name: caseName(c.number),
    title: c.title,
  };
}

/** 与件文を、空行・改行で段落に分ける。 */
export function splitParagraphs(body: string): string[] {
  return body
    .split(/\r?\n/)
    .map((p) => p.trim())
    .filter((p) => p !== "");
}

export function toQuestion(q: ApiCaseQuestion): Question {
  return {
    id: q.id,
    number: q.number,
    subNumber: q.sub_number,
    label: questionLabel(q.number, q.sub_number),
    points: q.points,
    limit: q.char_limit,
    text: q.body,
  };
}

export function toCaseData(c: ApiCaseDetail): CaseData {
  return {
    id: c.id,
    title: caseName(c.number),
    year: yearLabel(c.year),
    paragraphs: splitParagraphs(c.body),
    questions: c.questions.map(toQuestion),
  };
}

/** 事例を新しい年度から、事例番号順に並べる。 */
export function sortCases(cases: CaseSummary[]): CaseSummary[] {
  return [...cases].sort((a, b) => b.year - a.year || a.number - b.number);
}

/** クエリの case（1〜4）を事例番号に直す。不正な値は null。 */
export function parseCaseParam(value: string | string[] | undefined): number | null {
  if (typeof value !== "string" || !/^[1-4]$/.test(value)) return null;
  return Number(value);
}
