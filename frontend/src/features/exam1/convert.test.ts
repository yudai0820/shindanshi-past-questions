import { describe, expect, it } from "vitest";
import { figureUrls, questionTitle, toQuestion, yearLabel } from "./convert";

describe("figureUrls", () => {
  it("枚数ぶんの画像の URL を順に返す", () => {
    expect(figureUrls("abc", 2)).toEqual([
      "/api/exam1/questions/abc/figures/1",
      "/api/exam1/questions/abc/figures/2",
    ]);
  });
  it("0 枚・負の値は空", () => {
    expect(figureUrls("abc", 0)).toEqual([]);
    expect(figureUrls("abc", -1)).toEqual([]);
  });
});

const base = {
  id: "q1",
  number: 1,
  sub_number: null,
  lead: "",
  body: "本文",
  points: 2,
  has_figure: false,
};

describe("yearLabel", () => {
  it("西暦を和暦の年度にする", () => {
    expect(yearLabel(2026)).toBe("令和8年度");
    expect(yearLabel(2019)).toBe("令和元年度");
    expect(yearLabel(2018)).toBe("平成30年度");
  });
});

describe("toQuestion", () => {
  it("正解の記号から正解の番号を求める（5択）", () => {
    const q = toQuestion({
      ...base,
      choices: ["ア", "イ", "ウ", "エ", "オ"].map((label) => ({
        label,
        body: label,
      })),
      answer_label: "オ",
    });
    expect(q.correctIndex).toBe(4);
    expect(q.choices).toHaveLength(5);
  });

  it("解説があれば引き継ぎ、無ければ null", () => {
    const choices = [{ label: "ア", body: "a" }];
    const withExpl = toQuestion({
      ...base,
      choices,
      answer_label: "ア",
      explanation: "【正解の理由】\n理由",
    });
    expect(withExpl.explanation).toBe("【正解の理由】\n理由");
    for (const explanation of [null, "", undefined]) {
      const q = toQuestion({ ...base, choices, answer_label: "ア", explanation });
      expect(q.explanation).toBeNull();
    }
  });

  it("全員正解の問題は、正解の記号がなくてもエラーにならない", () => {
    const q = toQuestion({
      ...base,
      choices: [{ label: "ア", body: "a" }, { label: "イ", body: "b" }],
      answer_label: "-",
      all_correct: true,
    });
    expect(q.allCorrect).toBe(true);
    const normal = toQuestion({
      ...base,
      choices: [{ label: "ア", body: "a" }],
      answer_label: "ア",
    });
    expect(normal.allCorrect).toBe(false);
  });

  it("正解の記号が選択肢に無ければエラー", () => {
    expect(() =>
      toQuestion({
        ...base,
        choices: [{ label: "ア", body: "a" }],
        answer_label: "エ",
      }),
    ).toThrow();
  });
});

describe("questionTitle", () => {
  it("小問があれば設問の番号を付ける", () => {
    expect(questionTitle({ number: 3, subNumber: 2 })).toBe("第3問 設問2");
    expect(questionTitle({ number: 3, subNumber: null })).toBe("第3問");
  });
});
