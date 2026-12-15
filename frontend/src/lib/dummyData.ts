// CI・ローカルのビルド（本番 API に繋がらない環境）で使う、架空のサンプルデータ。
// 過去問の本文は含めない。キーは API のパス。
export const DUMMY_CASE_ID = "00000000-0000-4000-8000-000000000001";

export const DUMMY_RESPONSES: Record<string, unknown> = {
  "/api/subjects": {
    subjects: [{ id: 1, name: "サンプル科目", sort_order: 1 }],
  },
  "/api/subjects/1/years": { years: [{ year: 2024, question_count: 1 }] },
  "/api/subjects/1/years/2024/questions": {
    questions: [
      {
        id: "00000000-0000-4000-8000-000000000101",
        number: 1,
        sub_number: null,
        lead: "",
        body: "サンプル問題です。",
        points: 2,
        choices: [
          { label: "ア", body: "サンプル選択肢1" },
          { label: "イ", body: "サンプル選択肢2" },
        ],
        answer_label: "ア",
        has_figure: false,
        explanation: null,
      },
    ],
  },
  "/api/cases": {
    cases: [{ id: DUMMY_CASE_ID, year: 2024, number: 1, title: "サンプル事例" }],
  },
  ["/api/cases/" + DUMMY_CASE_ID]: {
    id: DUMMY_CASE_ID,
    year: 2024,
    number: 1,
    title: "サンプル事例",
    body: "サンプルの与件文です。",
    questions: [
      {
        id: "00000000-0000-4000-8000-000000000201",
        number: 1,
        sub_number: null,
        body: "サンプルの設問です。",
        char_limit: 100,
        points: 20,
      },
    ],
  },
};
