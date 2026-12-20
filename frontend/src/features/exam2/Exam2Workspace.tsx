"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { FreshOnVisit } from "@/components/FreshOnVisit";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "@/lib/utils";
import { countChars, isOverLimit } from "./answer";
import { getUsage, scoreAnswer } from "./api";
import { clearDraft, getDraftStorage, loadDraft, saveDraft } from "./draft";
import { isScoringReleased, SCORING_RELEASE, scoringNotice } from "./release";
import { ScoreError } from "./scoreError";
import {
  editAnswer,
  failScoring,
  finishScoring,
  initialQuestionState,
  rewrite,
  startScoring,
  type QuestionState,
} from "./state";
import { ScoringResultCard } from "./ScoringResultCard";
import type { CaseData, Usage } from "./types";
import { consumeOne, exhausted, remainingText, scoreAvailability } from "./usage";

type PanelTab = "passage" | "question";

// 別の事例・年度を開き直したときに、前回の設問・タブ・採点結果を残さない（docs/design.md 参照）。
// 解答の下書きだけは localStorage に残し、開いたときに戻す
export function Exam2Workspace({ data }: { data: CaseData }) {
  return (
    <FreshOnVisit>
      <WorkspaceBody data={data} />
    </FreshOnVisit>
  );
}

function WorkspaceBody({ data }: { data: CaseData }) {
  const [tab, setTab] = useState<PanelTab>("question");
  const [index, setIndex] = useState(0);
  const [states, setStates] = useState<Record<string, QuestionState>>({});
  const [usage, setUsage] = useState<Usage | null>(null);
  const released = isScoringReleased(SCORING_RELEASE);
  const notice = scoringNotice(SCORING_RELEASE);
  // 保存した下書きを戻した設問の ID
  const [restored, setRestored] = useState<Set<string>>(new Set());

  // localStorage はブラウザでしか読めないので、マウント後に下書きを戻す
  useEffect(() => {
    const storage = getDraftStorage();
    const next: Record<string, QuestionState> = {};
    const ids = new Set<string>();
    for (const q of data.questions) {
      const text = loadDraft(storage, data.id, q.id, q.limit);
      if (text !== null) {
        next[q.id] = { phase: "before", text };
        ids.add(q.id);
      }
    }
    // 外部（localStorage）の値をマウント時に1回だけ取り込む
    /* eslint-disable react-hooks/set-state-in-effect */
    setStates((prev) => ({ ...next, ...prev }));
    setRestored(ids);
    /* eslint-enable react-hooks/set-state-in-effect */
  }, [data]);

  useEffect(() => {
    // 未リリースの間は採点を使わないので、残り回数も取得しない
    if (!released) return;
    let cancelled = false;
    getUsage().then((u) => {
      if (!cancelled) setUsage(u);
    });
    return () => {
      cancelled = true;
    };
  }, [released]);

  const question = data.questions[index];
  const state = states[question.id] ?? initialQuestionState;
  const count = countChars(state.text);
  const over = isOverLimit(state.text, question.limit);
  const availability = scoreAvailability(usage, state.text, question.limit, SCORING_RELEASE);
  const isLast = index === data.questions.length - 1;

  function update(id: string, fn: (s: QuestionState) => QuestionState) {
    setStates((prev) => ({ ...prev, [id]: fn(prev[id] ?? initialQuestionState) }));
  }

  async function handleScore() {
    const id = question.id;
    const text = state.text;
    if (!availability.canScore) return;
    update(id, (s) => startScoring(s, question.limit));
    try {
      const result = await scoreAnswer({ questionId: id, answer: text });
      update(id, (s) => finishScoring(s, result));
      setUsage((u) => consumeOne(u));
    } catch (e) {
      const err = e instanceof ScoreError ? e : null;
      update(id, (s) => failScoring(s, err?.message ?? "採点できませんでした。"));
      if (err?.kind === "rate_limited") setUsage((u) => exhausted(u));
      // 失敗した採点も回数に含まれる（サーバー側で数えている）
      else if (err?.kind === "failed") setUsage((u) => consumeOne(u));
    }
    // 正確な残り回数を取り直す
    void getUsage().then((u) => {
      if (u) setUsage(u);
    });
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="border-b border-border bg-card">
        <div className="mx-auto flex w-full max-w-md flex-col gap-2 px-4 pt-2">
          <div className="flex items-center gap-1">
            <Link
              href="/#exam2"
              aria-label="トップへ戻る"
              className="flex min-h-11 min-w-11 items-center justify-center text-foreground"
            >
              <span aria-hidden="true">←</span>
            </Link>
            <div className="flex flex-col">
              <span className="text-base font-bold">{data.title}</span>
              <span className="text-sm text-muted-foreground">{data.year}</span>
            </div>
          </div>
          <Tabs value={tab} onValueChange={(v) => setTab(v as PanelTab)}>
            <TabsList variant="line" className="w-full group-data-horizontal/tabs:h-12">
              <TabsTrigger value="passage" className="min-h-11 text-base">
                与件文
              </TabsTrigger>
              <TabsTrigger value="question" className="min-h-11 text-base">
                設問・解答
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </div>
      </header>

      <div className="mx-auto w-full max-w-md flex-1">
        <section
          aria-label="与件文"
          className={cn(
            "flex-col gap-4 px-4 py-6",
            tab === "passage" ? "flex" : "hidden",
          )}
        >
          <h2 className="text-base font-semibold">与件文</h2>
          {data.paragraphs.map((p, i) => (
            <p key={i} className="flex gap-2 text-base leading-8">
              <span className="shrink-0 font-bold text-primary">{i + 1}</span>
              <span>{p}</span>
            </p>
          ))}
        </section>

        <section
          aria-label="設問・解答"
          className={cn(
            "flex-col gap-4 px-4 py-6",
            tab === "question" ? "flex" : "hidden",
          )}
        >
          <div className="flex flex-wrap gap-2">
            {data.questions.map((q, i) => (
              <Button
                key={q.id}
                variant={i === index ? "default" : "outline"}
                className="min-h-11 flex-1 whitespace-normal"
                aria-current={i === index ? "true" : undefined}
                onClick={() => setIndex(i)}
              >
                {q.label}
              </Button>
            ))}
          </div>

          <Card>
            <CardHeader>
              <CardTitle className="text-primary">
                {question.label}（配点{question.points}点）
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-base leading-8">{question.text}</p>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle>あなたの解答</CardTitle>
            </CardHeader>
            <CardContent className="flex flex-col gap-2">
              {restored.has(question.id) && state.phase === "before" && state.text !== "" && (
                <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
                  <span>前回の下書きを表示しています</span>
                  <Button
                    variant="ghost"
                    size="sm"
                    className="min-h-11"
                    onClick={() => {
                      clearDraft(getDraftStorage(), data.id, question.id);
                      update(question.id, () => initialQuestionState);
                      setRestored((prev) => {
                        const next = new Set(prev);
                        next.delete(question.id);
                        return next;
                      });
                    }}
                  >
                    下書きを消す
                  </Button>
                </div>
              )}
              <Textarea
                aria-label="解答欄"
                className="min-h-40 text-base leading-8"
                value={state.text}
                readOnly={state.phase !== "before"}
                disabled={state.phase === "scoring"}
                onChange={(e) => {
                  const text = e.target.value;
                  update(question.id, (s) => editAnswer(s, text));
                  saveDraft(getDraftStorage(), data.id, question.id, text);
                }}
              />
              <div className="flex items-center justify-between text-sm">
                <span className={cn(over ? "font-bold text-incorrect" : "text-muted-foreground")}>
                  {over ? "⚠ 字数オーバー　" : ""}
                  {count} / {question.limit}字
                </span>
              </div>
              <Progress
                value={Math.min(count, question.limit)}
                max={question.limit}
                aria-label="字数"
              />
            </CardContent>
          </Card>

          {state.phase === "before" && (
            <div className="flex flex-col gap-2">
              <Button
                size="lg"
                className="min-h-11 w-full"
                disabled={!availability.canScore}
                onClick={handleScore}
              >
                AI で採点する
              </Button>
              {notice !== null && (
                <div className="flex justify-center">
                  <Badge variant="secondary" className="h-auto whitespace-normal py-1 text-sm">
                    {notice}
                  </Badge>
                </div>
              )}
              {state.error && (
                <p role="alert" className="rounded-lg bg-incorrect-soft p-3 text-sm text-incorrect">
                  {state.error}
                </p>
              )}
              {!availability.canScore && availability.reason && (
                <p role="alert" className="text-sm text-incorrect">
                  {availability.reason}
                </p>
              )}
              <RemainingNote usage={usage} />
            </div>
          )}

          {state.phase === "scoring" && (
            <>
              <div className="flex flex-col gap-2">
                <Button size="lg" className="min-h-11 w-full" disabled>
                  採点中…
                </Button>
                <RemainingNote usage={usage} />
              </div>
              <Card aria-busy="true" aria-label="採点結果を準備中">
                <CardContent className="flex flex-col gap-4">
                  <div className="h-10 w-1/3 animate-pulse rounded-lg bg-muted" />
                  <div className="h-4 w-full animate-pulse rounded-lg bg-muted" />
                  <div className="h-4 w-full animate-pulse rounded-lg bg-muted" />
                  <div className="h-4 w-2/3 animate-pulse rounded-lg bg-muted" />
                </CardContent>
              </Card>
            </>
          )}

          {state.phase === "result" && (
            <>
              <ScoringResultCard result={state.result} />

              <p
                role="note"
                className="rounded-lg bg-muted p-4 text-sm text-muted-foreground"
              >
                この点数と講評は AI による参考評価です。試験の公式な採点基準や模範解答に基づくものではありません。
              </p>

              <div className="flex flex-col gap-2">
                <div className="grid grid-cols-2 gap-2">
                  <Button
                    variant="outline"
                    size="lg"
                    className="min-h-11"
                    onClick={() => update(question.id, rewrite)}
                  >
                    書き直す
                  </Button>
                  <Button
                    size="lg"
                    className="min-h-11"
                    disabled={isLast}
                    onClick={() => setIndex(index + 1)}
                  >
                    次の設問へ
                  </Button>
                </div>
                <RemainingNote usage={usage} />
              </div>
            </>
          )}
        </section>
      </div>
    </div>
  );
}

function RemainingNote({ usage }: { usage: Usage | null }) {
  const text = remainingText(usage);
  if (text === null) return null;
  return <span className="text-center text-sm text-muted-foreground">{text}</span>;
}
