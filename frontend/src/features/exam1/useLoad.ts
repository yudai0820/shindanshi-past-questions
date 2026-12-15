"use client";

import { useEffect, useState } from "react";

export type LoadState<T> =
  | { status: "loading" }
  | { status: "done"; data: T }
  | { status: "error" };

/**
 * 非同期にデータを読み込む。key が変わると読み込み直す（古い結果は捨てる）。
 * load は key から作れる関数を渡すこと。
 */
export function useLoad<T>(key: string, load: () => Promise<T>): LoadState<T> {
  const [result, setResult] = useState<{
    key: string;
    state: LoadState<T>;
  } | null>(null);

  useEffect(() => {
    let cancelled = false;
    load().then(
      (data) => {
        if (!cancelled) setResult({ key, state: { status: "done", data } });
      },
      () => {
        if (!cancelled) setResult({ key, state: { status: "error" } });
      },
    );
    return () => {
      cancelled = true;
    };
    // load は key から決まる
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);

  return result && result.key === key ? result.state : { status: "loading" };
}
