import { Suspense } from "react";
import { AppHeader } from "@/components/AppHeader";
import { HomeLoader } from "@/features/home/HomeLoader";

// トップ：1次の科目と2次の事例を並べ、押すと画面を移さずボトムシートで年度を選べる（スマホファースト）
export default function Home() {
  return (
    <>
      <AppHeader />
      <main className="mx-auto flex w-full max-w-md flex-1 flex-col px-4 py-6">
        {/* 科目・年度・事例はサーバーで取得（キャッシュ）して HTML に含める */}
        <Suspense fallback={null}>
          <HomeLoader />
        </Suspense>
      </main>
    </>
  );
}
