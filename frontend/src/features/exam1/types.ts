export type Question = {
  id: number;
  text: string;
  /** 選択肢（ア〜エの順） */
  choices: string[];
  /** 正解の選択肢の番号（0 始まり） */
  correctIndex: number;
  explanation: string;
  /** 誤りの選択肢ごとの補足 */
  notes: string[];
};

export type Exam1Session = {
  subjectId: number;
  subjectName: string;
  year: number;
  yearLabel: string;
  questions: Question[];
};
