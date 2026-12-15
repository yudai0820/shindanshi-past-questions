import { describe, expect, it } from "vitest";
import { buildExam1Session } from "./session";

const subjects = [{ id: 1, name: "経済学・経済政策", sortOrder: 1 }];

describe("buildExam1Session", () => {
  it("科目か問題が無ければ null", () => {
    expect(buildExam1Session(subjects, null, 1, 2024)).toBeNull();
    expect(buildExam1Session(subjects, { questions: [] }, 9, 2024)).toBeNull();
  });
  it("科目名と年度を付ける", () => {
    const s = buildExam1Session(subjects, { questions: [] }, 1, 2024);
    expect(s?.subjectName).toBe("経済学・経済政策");
    expect(s?.year).toBe(2024);
    expect(s?.questions).toEqual([]);
  });
});
