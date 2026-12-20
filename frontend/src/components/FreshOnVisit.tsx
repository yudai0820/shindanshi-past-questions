"use client";

import { useRouter } from "next/navigation";
import type { ReactNode } from "react";

// cacheComponents では、開いたページが非表示のまま残り、useState の値が次に開いたときにも引き継がれる。
// 演習・解答の画面は「開き直したら最初から」にしたいので、bfcacheId を key にして包む。
// bfcacheId は Link や router.push で新しく開いたときに変わり、ブラウザの戻る・進むでは変わらない
// （戻る・進むでは前の状態に戻る）。
export function FreshOnVisit({ children }: { children: ReactNode }) {
  const { bfcacheId } = useRouter();
  return <div key={bfcacheId} className="contents">{children}</div>;
}
