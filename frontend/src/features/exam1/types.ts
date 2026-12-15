export type Choice = {
  /** 記号（ア〜オ） */
  label: string;
  body: string;
};

export type Question = {
  id: string;
  /** 第N問 */
  number: number;
  /** 設問N（小問なしは null） */
  subNumber: number | null;
  /** 小問に共通のリード文（なければ空文字） */
  lead: string;
  body: string;
  points: number;
  /** 選択肢（ア〜オの順。4つの問題も5つの問題もある） */
  choices: Choice[];
  /** 正解の選択肢の番号（0 始まり） */
  correctIndex: number;
  /** 図表を含む可能性（図表の画像は未対応） */
  hasFigure: boolean;
  /** AI が作成した解説（未作成は null） */
  explanation: string | null;
};

export type Exam1Session = {
  subjectId: number;
  subjectName: string;
  year: number;
  yearLabel: string;
  questions: Question[];
};

export type Subject = {
  id: number;
  name: string;
  sortOrder: number;
};

export type YearSummary = {
  year: number;
  yearLabel: string;
  questionCount: number;
};
