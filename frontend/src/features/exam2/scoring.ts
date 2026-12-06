import { DUMMY_RESULT } from "./sample-data";
import type { ScoringInput, ScoringResult } from "./types";

const DUMMY_DELAY_MS = 2000;

// ダミー採点：約2秒待って固定の結果を返す（後続で API 呼び出しに差し替える）
export async function scoreAnswer(input: ScoringInput): Promise<ScoringResult> {
  void input;
  await new Promise((resolve) => setTimeout(resolve, DUMMY_DELAY_MS));
  return DUMMY_RESULT;
}
