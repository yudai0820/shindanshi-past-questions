// トップページの2次の事例カード。
export const EXAM2_CASES = [
  { name: "事例Ⅰ", theme: "組織・人事" },
  { name: "事例Ⅱ", theme: "マーケティング・流通" },
  { name: "事例Ⅲ", theme: "生産・技術" },
  { name: "事例Ⅳ", theme: "財務・会計" },
] as const;

/** 事例カードの遷移先（事例の番号は 1 から）。その事例の年度一覧へ進む */
export function exam2CaseHref(index: number): string {
  return `/exam2/${index + 1}`;
}
