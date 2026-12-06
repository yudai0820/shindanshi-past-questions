export type Rating = "good" | "fair" | "poor";

export type CriterionResult = {
  label: string;
  rating: Rating;
};

export type ScoringResult = {
  score: number;
  maxScore: number;
  criteria: CriterionResult[];
  comment: string;
  hints: string[];
};

export type ScoringInput = {
  caseId: string;
  questionId: string;
  answer: string;
};

export type Question = {
  id: string;
  number: number;
  points: number;
  limit: number;
  text: string;
};

export type CaseData = {
  id: string;
  title: string;
  year: string;
  paragraphs: string[];
  questions: Question[];
};
