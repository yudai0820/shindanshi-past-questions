"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "@/lib/utils";
import { countChars, isOverLimit } from "./answer";
import { getUsage, scoreAnswer } from "./api";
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
import type { CaseData, Rating, Usage } from "./types";
import { consumeOne, exhausted, remainingText, scoreAvailability } from "./usage";

const RATING_VIEW: Record<Rating, { mark: string; text: string; className: string }> = {
  good: { mark: "◎", text: "良い", className: "bg-success-soft text-success" },
  fair: { mark: "○", text: "おおむね良い", className: "bg-accent text-accent-foreground" },
  poor: { mark: "△", text: "要改善", className: "bg-incorrect-soft text-incorrect" },
};

type PanelTab = "passage" | "question";

export function Exam2Workspace({ data }: { data: CaseData }) {
  const [tab, setTab] = useState<PanelTab>("question");
  const [index, setIndex] = useState(0);
  const [states, setStates] = useState<Record<string, QuestionState>>({});
  const [usage, setUsage] = useState<Usage | null>(null);

  useEffect(() => {
    let cancelled = false;
    getUsage().then((u) => {
      if (!cancelled) setUsage(u);
    });
    return () => {
      cancelled = true;
    };
  }, []);

  const question = data.questions[index];
  const state = states[question.id] ?? initialQuestionState;
  const count = countChars(state.text);
  const over = isOverLimit(state.text, question.limit);
  const availability = scoreAvailability(usage, state.text, question.limit);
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
        <div className="mx-auto flex w-full max-w-[1120px] flex-col gap-2 px-4 pt-2 sm:px-6">
          <div className="flex items-center gap-1">
            <Link
              href="/exam2"
              aria-label="事例の選択に戻る"
              className="flex min-h-11 min-w-11 items-center justify-center text-foreground"
            >
              <span aria-hidden="true">←</span>
            </Link>
            <div className="flex flex-col">
              <span className="text-base font-bold">{data.title}</span>
              <span className="text-sm text-muted-foreground">{data.year}</span>
            </div>
          </div>
          <Tabs value={tab} onValueChange={(v) => setTab(v as PanelTab)} className="lg:hidden">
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

      <div className="mx-auto w-full max-w-[1120px] flex-1 lg:grid lg:min-h-0 lg:grid-cols-2 lg:gap-8 lg:px-6">
        <section
          aria-label="与件文"
          className={cn(
            "flex-col gap-4 px-4 py-8 sm:px-6 lg:flex lg:overflow-y-auto lg:px-0",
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
            "flex-col gap-4 px-4 py-8 sm:px-6 lg:flex lg:overflow-y-auto lg:px-0",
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
              <Textarea
                aria-label="解答欄"
                className="min-h-40 text-base leading-8"
                value={state.text}
                readOnly={state.phase !== "before"}
                disabled={state.phase === "scoring"}
                onChange={(e) => update(question.id, (s) => editAnswer(s, e.target.value))}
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
              <Card aria-label="採点結果" className="border-2 border-primary">
                <CardContent className="flex flex-col gap-4">
                  <div className="flex items-start justify-between">
                    <div className="flex flex-col gap-1">
                      <span className="text-sm font-bold text-primary">AI 採点結果</span>
                      <span className="text-2xl font-bold">
                        {state.result.score}
                        <span className="text-base text-muted-foreground">
                          {" "}
                          / {state.result.maxScore}点
                        </span>
                      </span>
                    </div>
                    <Badge variant="outline">参考評価</Badge>
                  </div>
                  <Progress value={state.result.score} max={state.result.maxScore} aria-label="得点" />

                  <div className="flex flex-col gap-2">
                    <h3 className="text-base font-semibold">観点別の評価</h3>
                    <ul className="flex flex-col">
                      {state.result.criteria.map((c) => {
                        const v = RATING_VIEW[c.rating];
                        return (
                          <li
                            key={c.label}
                            className="flex min-h-11 items-center justify-between gap-2 border-t border-border"
                          >
                            <span className="text-sm">{c.label}</span>
                            <span className={cn("rounded-md px-2 py-1 text-sm font-bold", v.className)}>
                              {v.mark} {v.text}
                            </span>
                          </li>
                        );
                      })}
                    </ul>
                  </div>

                  <div className="flex flex-col gap-2">
                    <h3 className="text-base font-semibold">講評</h3>
                    <p className="text-base leading-8">{state.result.comment}</p>
                  </div>

                  <div className="flex flex-col gap-2">
                    <h3 className="text-base font-semibold">改善のヒント</h3>
                    <ul className="list-disc pl-5 text-base leading-8">
                      {state.result.hints.map((h) => (
                        <li key={h}>{h}</li>
                      ))}
                    </ul>
                  </div>
                </CardContent>
              </Card>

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
