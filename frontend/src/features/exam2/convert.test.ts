import { describe, expect, it } from "vitest";
import {
  caseName,
  parseCaseParam,
  questionLabel,
  sortCases,
  splitParagraphs,
  toCaseData,
  toCaseSummary,
} from "./convert";

describe("表示名", () => {
  it("事例番号をローマ数字にする", () => {
    expect(caseName(1)).toBe("事例Ⅰ");
    expect(caseName(4)).toBe("事例Ⅳ");
  });
  it("小問があれば設問番号つき、なければ第N問だけ", () => {
    expect(questionLabel(1, 2)).toBe("第1問（設問2）");
    expect(questionLabel(3, null)).toBe("第3問");
  });
});

describe("toCaseData", () => {
  const api = {
    id: "c1",
    year: 2025,
    number: 2,
    title: "事例Ⅱ（マーケティング）",
    body: "A社は…\n\n  B社は…\n",
    questions: [
      { id: "q1", number: 1, sub_number: null, body: "設問1", char_limit: 80, points: 20 },
      { id: "q2", number: 2, sub_number: 1, body: "設問2", char_limit: 60, points: 10 },
    ],
  };
  it("与件文を段落に分け、設問を画面用に変換する", () => {
    const d = toCaseData(api);
    expect(d.title).toBe("事例Ⅱ");
    expect(d.year).toBe("令和7年度");
    expect(d.paragraphs).toEqual(["A社は…", "B社は…"]);
    expect(d.questions[0]).toMatchObject({ label: "第1問", limit: 80, points: 20, text: "設問1" });
    expect(d.questions[1].label).toBe("第2問（設問1）");
  });
  it("一覧用の変換", () => {
    expect(toCaseSummary(api)).toMatchObject({ yearLabel: "令和7年度", name: "事例Ⅱ" });
  });
});

describe("splitParagraphs", () => {
  it("空行を除く", () => {
    expect(splitParagraphs("a\r\n\r\nb")).toEqual(["a", "b"]);
    expect(splitParagraphs("")).toEqual([]);
  });
});

describe("sortCases", () => {
  it("新しい年度から、事例番号順", () => {
    const c = (year: number, number: number) =>
      toCaseSummary({ id: `${year}-${number}`, year, number, title: "" });
    const sorted = sortCases([c(2025, 2), c(2026, 1), c(2025, 1)]);
    expect(sorted.map((x) => x.id)).toEqual(["2026-1", "2025-1", "2025-2"]);
  });
});

describe("parseCaseParam", () => {
  it("1〜4 だけ受け付ける", () => {
    expect(parseCaseParam("3")).toBe(3);
    expect(parseCaseParam("0")).toBeNull();
    expect(parseCaseParam("5")).toBeNull();
    expect(parseCaseParam("1x")).toBeNull();
    expect(parseCaseParam(["1"])).toBeNull();
    expect(parseCaseParam(undefined)).toBeNull();
  });
});
