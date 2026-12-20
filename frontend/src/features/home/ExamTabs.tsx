"use client";

import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
  type TouchEvent,
} from "react";
import { cn } from "@/lib/utils";
import { hashForTab, tabFromHash } from "./yearSheet";
import { EXAM_TABS, EXAM_TAB_LABELS, tabAfterSwipe, tabFromKey, type ExamTab } from "./examTabs";

// トップの1次／2次の切り替え。中身はサーバーで生成した要素を props で受け取る（静的生成を崩さない）
export function ExamTabs({ exam1, exam2 }: { exam1: ReactNode; exam2: ReactNode }) {
  const [tab, setTabState] = useState<ExamTab>("exam1");

  // タブは URL のハッシュ（#exam2）にも持つ。問題の画面から戻ったとき元のタブを開く（静的生成のまま、searchParams は使わない）
  const setTab = useCallback((next: ExamTab | ((cur: ExamTab) => ExamTab)) => {
    setTabState((cur) => {
      const value = typeof next === "function" ? next(cur) : next;
      if (value !== cur) {
        window.history.replaceState(null, "", window.location.pathname + hashForTab(value));
      }
      return value;
    });
  }, []);

  useEffect(() => {
    const sync = () => setTabState(tabFromHash(window.location.hash));
    sync();
    window.addEventListener("hashchange", sync);
    return () => window.removeEventListener("hashchange", sync);
  }, []);
  const start = useRef<{ x: number; y: number } | null>(null);
  const tabRefs = useRef<Record<ExamTab, HTMLButtonElement | null>>({ exam1: null, exam2: null });
  const panels: Record<ExamTab, ReactNode> = { exam1, exam2 };

  function onKeyDown(e: KeyboardEvent) {
    const next = tabFromKey(tab, e.key);
    if (next) {
      e.preventDefault();
      setTab(next);
      tabRefs.current[next]?.focus();
    }
  }

  function onTouchStart(e: TouchEvent) {
    const t = e.touches[0];
    start.current = { x: t.clientX, y: t.clientY };
  }

  function onTouchEnd(e: TouchEvent) {
    const s = start.current;
    start.current = null;
    if (!s) return;
    const t = e.changedTouches[0];
    setTab((cur) => tabAfterSwipe(cur, t.clientX - s.x, t.clientY - s.y));
  }

  const index = EXAM_TABS.indexOf(tab);

  return (
    <div className="flex flex-col gap-4">
      <div
        role="tablist"
        aria-label="試験の切り替え"
        onKeyDown={onKeyDown}
        className="grid grid-cols-2 rounded-xl bg-muted p-1"
      >
        {EXAM_TABS.map((t) => (
          <button
            key={t}
            ref={(el) => {
              tabRefs.current[t] = el;
            }}
            type="button"
            role="tab"
            id={"home-tab-" + t}
            aria-selected={tab === t}
            aria-controls={"home-panel-" + t}
            tabIndex={tab === t ? 0 : -1}
            onClick={() => setTab(t)}
            className={cn(
              "min-h-11 rounded-lg text-base",
              tab === t ? "bg-card font-bold text-primary shadow-sm" : "text-muted-foreground",
            )}
          >
            {EXAM_TAB_LABELS[t]}
          </button>
        ))}
      </div>

      <div className="overflow-hidden" onTouchStart={onTouchStart} onTouchEnd={onTouchEnd}>
        <div
          className="flex transition-transform duration-300 ease-out motion-reduce:transition-none"
          style={{ transform: "translateX(-" + index * 100 + "%)" }}
        >
          {EXAM_TABS.map((t) => (
            <div
              key={t}
              role="tabpanel"
              id={"home-panel-" + t}
              aria-labelledby={"home-tab-" + t}
              inert={tab !== t}
              className="w-full shrink-0"
            >
              {panels[t]}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
