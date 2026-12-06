// 字数は改行を除いた文字数。絵文字などは書記素（見た目の1字）単位で数える
export function countChars(text: string): number {
  const withoutBreaks = text.replace(/[\r\n]/g, "");
  const segmenter = new Intl.Segmenter("ja", { granularity: "grapheme" });
  let n = 0;
  for (const _ of segmenter.segment(withoutBreaks)) {
    void _;
    n++;
  }
  return n;
}

export function isOverLimit(text: string, limit: number): boolean {
  return countChars(text) > limit;
}

// 「AI で採点する」を押せるか（空・制限超過・採点中は不可）
export function canScore(text: string, limit: number): boolean {
  const n = countChars(text);
  return n > 0 && n <= limit;
}
