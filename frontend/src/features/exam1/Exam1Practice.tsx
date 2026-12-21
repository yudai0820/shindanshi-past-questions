"use client";

import Link from "next/link";
import { useCallback, useEffect, useRef, useState } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { FreshOnVisit } from "@/components/FreshOnVisit";
import { Progress } from "@/components/ui/progress";
import { cn } from "@/lib/utils";
import {
  ALL_CORRECT_NOTICE,
  answeredCount,
  canGoBack,
  choiceFromKey,
  correctAnswerText,
  currentAnswer,
  initialState,
  isCorrect,
  isFinished,
  isHorizontalDrag,
  isNearThreshold,
  limitedOffset,
  nextQuestion,
  previousQuestion,
  selectChoice,
  skipQuestion,
  skippedIndexes,
  summarize,
  swipeAction,
  swipeDirection,
  type SwipeDirection,
} from "./practice";
import { saveAnswer } from "./api";
import { questionTitle } from "./convert";
import type { Exam1Session } from "./types";

function CheckIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <circle cx="12" cy="12" r="10" />
      <path d="M8 12.5l3 3 5-6" />
    </svg>
  );
}

function CrossIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      aria-hidden="true"
      className={className}
    >
      <circle cx="12" cy="12" r="10" />
      <path d="M15 9l-6 6M9 9l6 6" />
    </svg>
  );
}

type PracticeProps = {
  session: Exam1Session;
  /** 戻り先（解き直しでは学習履歴） */
  backHref?: string;
  backLabel?: string;
};

// 開き直したら1問目から始める（cacheComponents で画面の状態が残るのを防ぐ。docs/design.md 参照）
export function Exam1Practice(props: PracticeProps) {
  return (
    <FreshOnVisit>
      <PracticeBody {...props} />
    </FreshOnVisit>
  );
}

function PracticeBody({
  session,
  backHref = "/",
  backLabel = "トップへ戻る",
}: PracticeProps) {
  const { questions } = session;
  const total = questions.length;
  const [state, setState] = useState(() => initialState(total));
  const [saveFailed, setSaveFailed] = useState(false);

  const finished = isFinished(state);
  const question = finished ? null : questions[state.index];
  const answer = currentAnswer(state);

  const choose = useCallback(
    (choice: number) => {
      if (!question) return;
      const next = selectChoice(state, choice, question.choices.length);
      if (next === state) return;
      setState(next);
      // 保存はバックグラウンドで行い、正誤表示は待たない。失敗したときだけ控えめに知らせる
      void saveAnswer(question.id, question.choices[choice].label).then((ok) => {
        if (!ok) setSaveFailed(true);
      });
    },
    [question, state],
  );
  const next = useCallback(() => setState((s) => nextQuestion(s)), []);
  // スキップした問題は解答として送信しない（未解答のまま。学習履歴にも残さない）
  const skip = useCallback(() => setState((s) => skipQuestion(s)), []);
  const back = useCallback(() => setState((s) => previousQuestion(s)), []);

  // 左右のスワイプ：左はスキップ（解答済みなら次へ）、右は戻る。タッチ操作だけが対象
  const [dragX, setDragX] = useState(0);
  const [dragging, setDragging] = useState(false);
  const drag = useRef<{
    id: number;
    x: number;
    y: number;
    lock: "horizontal" | "vertical" | null;
  } | null>(null);
  const prefersReducedMotion = () =>
    typeof window !== "undefined" &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const runSwipe = (direction: SwipeDirection) => {
    const action = swipeAction(state, direction);
    if (action === "back") back();
    else if (action === "skip") skip();
    else if (action === "next") next();
  };
  const endDrag = () => {
    drag.current = null;
    setDragging(false);
    setDragX(0);
  };
  const onPointerDown = (e: React.PointerEvent) => {
    if (e.pointerType === "mouse") return;
    drag.current = { id: e.pointerId, x: e.clientX, y: e.clientY, lock: null };
  };
  const onPointerMove = (e: React.PointerEvent) => {
    const d = drag.current;
    if (!d || d.id !== e.pointerId || d.lock === "vertical") return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (d.lock === null) {
      if (Math.max(Math.abs(dx), Math.abs(dy)) < 10) return;
      d.lock = isHorizontalDrag(dx, dy) ? "horizontal" : "vertical";
      if (d.lock === "vertical") return;
      setDragging(true);
    }
    if (!prefersReducedMotion()) setDragX(dx);
  };
  const onPointerUp = (e: React.PointerEvent) => {
    const d = drag.current;
    if (!d || d.id !== e.pointerId) return;
    const direction =
      d.lock === "horizontal"
        ? swipeDirection(e.clientX - d.x, e.clientY - d.y)
        : null;
    endDrag();
    if (direction) runSwipe(direction);
  };
  const dragDirection: SwipeDirection = dragX < 0 ? "left" : "right";
  const dragOffsetPx = limitedOffset(
    dragX,
    swipeAction(state, dragDirection) !== "none",
  );

  // PC：1〜4（5択の問題は 1〜5）で選択、Enter で次の問題へ
  useEffect(() => {
    if (!question) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey || e.isComposing) return;
      if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
        e.preventDefault();
        if (e.key === "ArrowLeft") back();
        else if (currentAnswer(state) !== null) next();
        else skip();
        return;
      }
      if (e.key === "Enter") {
        // ボタンにフォーカス中の Enter はクリックとして処理される（二重進行を防ぐ）
        if (e.target instanceof HTMLElement && e.target.closest("button, a")) {
          return;
        }
        next();
        return;
      }
      const choice = choiceFromKey(e.key, question.choices.length);
      if (choice !== null) choose(choice);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [question, state, choose, next, skip, back]);

  const header = (
    <header className="border-b border-border bg-card">
      <div className="mx-auto flex w-full max-w-md flex-col gap-2 px-4 py-2">
        <div className="flex items-center gap-1">
          <Link
            href={backHref}
            aria-label={backLabel}
            className="-ml-3 flex size-11 items-center justify-center text-foreground"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className="size-6"
            >
              <path d="M15 18l-6-6 6-6" />
            </svg>
          </Link>
          <div className="flex flex-1 flex-col">
            <span className="text-base font-semibold">
              {session.subjectName}
            </span>
            <span className="text-sm text-muted-foreground">
              {session.yearLabel}
            </span>
          </div>
        </div>
        <Progress
          value={
            ((answeredCount(state) + skippedIndexes(state).length) / total) *
            100
          }
          aria-label="進捗"
          className="gap-2"
        >
          <span className="text-sm font-semibold">
            {finished ? `全${total}問` : `${state.index + 1}問目 / 全${total}問`}
          </span>
        </Progress>
      </div>
    </header>
  );

  if (!question) {
    const {
      correct,
      answered: answeredTotal,
      skipped,
    } = summarize(
      state,
      questions.map((q) => q.correctIndex),
      questions.map((q) => q.allCorrect),
    );
    const skippedList = skippedIndexes(state);
    return (
      <>
        {header}
        <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-6 px-4 py-6">
          <Card>
            <CardContent className="flex flex-col items-center gap-4 text-center">
              <h1 className="text-2xl font-bold">結果</h1>
              <p role="status" className="text-base">
                <span className="text-2xl font-bold text-primary">
                  {answeredTotal}問中{correct}問正解
                </span>
              </p>
              {skipped > 0 && (
                <p className="text-sm text-muted-foreground">
                  スキップ {skipped}問（正誤の集計には含めていません）
                </p>
              )}
            </CardContent>
          </Card>
          {skippedList.length > 0 && (
            <section className="flex flex-col gap-2">
              <h2 className="text-base font-semibold">スキップした問題</h2>
              <ul className="flex flex-col gap-2">
                {skippedList.map((i) => {
                  const q = questions[i];
                  return (
                    <li key={q.id}>
                      <details className="rounded-xl border border-border bg-card p-4">
                        <summary className="min-h-11 cursor-pointer text-base font-semibold">
                          {questionTitle(q)}
                        </summary>
                        <div className="flex flex-col gap-2 pt-2">
                          <p className="text-base leading-relaxed whitespace-pre-wrap">
                            {q.body}
                          </p>
                          <p className="text-sm">
                            正解：<strong>{correctAnswerText(q)}</strong>
                          </p>
                          <p className="text-base leading-relaxed whitespace-pre-wrap text-muted-foreground">
                            {q.explanation || "解説は準備中です"}
                          </p>
                        </div>
                      </details>
                    </li>
                  );
                })}
              </ul>
            </section>
          )}
          <Link
            href={backHref}
            className={cn(
              buttonVariants({ size: "lg" }),
              "min-h-12 w-full text-base",
            )}
          >
            {backLabel}
          </Link>
        </main>
      </>
    );
  }

  const answered = answer !== null;
  const correct =
    answered && isCorrect(answer, question.correctIndex, question.allCorrect);

  return (
    <>
      {header}
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-4 px-4 pt-4 pb-28">
        {answered && (
          <div
            role="status"
            className={cn(
              "order-1 flex items-center gap-3 rounded-xl border p-4",
              correct
                ? "border-success bg-success-soft text-success"
                : "border-incorrect bg-incorrect-soft text-incorrect",
            )}
          >
            {correct ? (
              <CheckIcon className="size-8 shrink-0" />
            ) : (
              <CrossIcon className="size-8 shrink-0" />
            )}
            <div className="flex flex-col">
              <span className="text-base font-bold">
                {correct ? "正解" : "不正解"}
              </span>
              {(!correct || question.allCorrect) && (
                <span className="text-sm text-foreground">
                  正解：<strong>{correctAnswerText(question)}</strong>
                </span>
              )}
            </div>
          </div>
        )}

        <div className="order-2 flex min-w-0 flex-col gap-4">
          {/* 戻る・スキップは画面上部に置く（下までスクロールしなくても押せるように） */}
          <div className="-mb-2 flex items-center justify-between">
            {canGoBack(state) ? (
              <Button
                variant="ghost"
                size="sm"
                onClick={back}
                className="min-h-11 px-3 text-sm text-muted-foreground"
              >
                ‹ 戻る
              </Button>
            ) : (
              <span />
            )}
            <Button
              variant="ghost"
              size="sm"
              onClick={answered ? next : skip}
              className="min-h-11 px-3 text-sm text-muted-foreground"
            >
              {answered ? "次へ ›" : "スキップ"}
            </Button>
          </div>
          <div
            className="relative flex flex-col gap-4"
            style={{
              touchAction: "pan-y",
              transform: dragX
                ? `translateX(${dragOffsetPx}px) rotate(${(dragOffsetPx / 48) * 2}deg)`
                : undefined,
              transition: dragging ? "none" : "transform 150ms ease-out",
            }}
            onPointerDown={onPointerDown}
            onPointerMove={onPointerMove}
            onPointerUp={onPointerUp}
            onPointerCancel={endDrag}
          >
            {isNearThreshold(dragX) && (
              <span
                aria-hidden="true"
                className={cn(
                  "pointer-events-none absolute -top-1 text-xs font-bold text-muted-foreground opacity-60",
                  dragX < 0 ? "right-1" : "left-1",
                )}
              >
                {dragX < 0 ? (answered ? "次へ" : "スキップ") : "戻る"}
              </span>
            )}
          <section className="flex flex-col gap-2 rounded-xl border border-border bg-card p-4">
            <h1 className="text-sm font-bold text-primary">
              {questionTitle(question)}
            </h1>
            {question.allCorrect && (
              <p
                role="note"
                className="rounded-lg bg-muted p-3 text-sm leading-relaxed text-muted-foreground"
              >
                {ALL_CORRECT_NOTICE}
              </p>
            )}
            {question.lead && (
              <p className="text-base leading-relaxed whitespace-pre-wrap">
                {question.lead}
              </p>
            )}
            <p className="text-base leading-relaxed whitespace-pre-wrap">
              {question.body}
            </p>
            {question.figureUrls.map((url, i) => (
              <a
                key={url}
                href={url}
                target="_blank"
                rel="noreferrer"
                aria-label={`図表${i + 1}を拡大して開く`}
                className="block overflow-hidden rounded-lg border border-border bg-background"
              >
                {/* 問題の PDF から切り出した画像。タップで拡大（別タブで原寸）する */}
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={url}
                  alt={`図表${i + 1}`}
                  loading="lazy"
                  className="h-auto w-full"
                />
              </a>
            ))}
            {question.hasFigure && question.figureUrls.length === 0 && (
              <p className="text-xs text-muted-foreground">
                図表は準備中です
              </p>
            )}
          </section>

          <ul className="flex flex-col gap-2">
            {question.choices.map((choice, i) => {
              const isSelected = answer === i;
              const isAnswer =
                answered &&
                (question.allCorrect ? isSelected : i === question.correctIndex);
              const isWrongPick = answered && isSelected && !isAnswer;
              const tag = isWrongPick
                ? "あなたの解答"
                : isAnswer
                  ? "正解"
                  : null;
              return (
                <li key={i}>
                  <button
                    type="button"
                    disabled={answered}
                    onClick={() => choose(i)}
                    className={cn(
                      "flex min-h-11 w-full items-start gap-3 rounded-xl border bg-card p-4 text-left text-base leading-relaxed text-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                      !answered && "border-input hover:bg-accent",
                      answered && !isAnswer && !isWrongPick &&
                        "border-border text-muted-foreground",
                      isAnswer && "border-2 border-success bg-success-soft",
                      isWrongPick &&
                        "border-2 border-incorrect bg-incorrect-soft",
                    )}
                  >
                    <span
                      className={cn(
                        "flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-sm font-bold",
                        isAnswer && "bg-success text-primary-foreground",
                        isWrongPick && "bg-incorrect text-primary-foreground",
                      )}
                    >
                      {choice.label}
                    </span>
                    <span className="flex flex-col gap-1">
                      {tag && (
                        <span
                          className={cn(
                            "flex items-center gap-1 text-xs font-bold",
                            isAnswer ? "text-success" : "text-incorrect",
                          )}
                        >
                          {isAnswer ? (
                            <CheckIcon className="size-4" />
                          ) : (
                            <CrossIcon className="size-4" />
                          )}
                          {tag}
                        </span>
                      )}
                      {choice.body && (
                        <span className="whitespace-pre-wrap">{choice.body}</span>
                      )}
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
          </div>
        </div>

        {answered && (
          <>
            <Card className="order-3">
              <CardContent className="flex flex-col gap-2">
                <h2 className="text-base font-semibold">解説</h2>
                {question.explanation ? (
                  <>
                    <p className="whitespace-pre-wrap text-base leading-relaxed">
                      {question.explanation}
                    </p>
                    <p className="text-sm text-muted-foreground">
                      AI が作成した解説です
                    </p>
                  </>
                ) : (
                  <p className="text-base leading-relaxed text-muted-foreground">
                    解説は準備中です
                  </p>
                )}
              </CardContent>
            </Card>
            {saveFailed && (
              <p className="order-3 text-sm text-muted-foreground">
                解答の記録を保存できませんでした（学習履歴に反映されない場合があります）
              </p>
            )}
            <div className="fixed inset-x-0 bottom-0 z-10 order-4 border-t border-border bg-card px-4 py-3">
              <div className="mx-auto w-full max-w-md">
                <Button
                  size="lg"
                  onClick={next}
                  className="min-h-12 w-full text-base font-bold"
                >
                  {state.index + 1 >= total ? "結果を見る" : "次の問題へ"}
                </Button>
              </div>
            </div>
          </>
        )}
      </main>
    </>
  );
}
