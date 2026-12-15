import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { Exam1SelectLoader } from "@/features/exam1/Exam1SelectLoader";

export default function Exam1Page() {
  return (
    <>
      <AppHeader />
      {/* 取得はリクエスト時から始まるため Suspense で囲む。取得済みのキャッシュがあれば待ちは出ない */}
      <Suspense fallback={null}>
        <Exam1SelectLoader subjectId={null} />
      </Suspense>
    </>
  );
}
