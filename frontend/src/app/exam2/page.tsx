import { AppHeader } from "@/components/AppHeader";
import { Exam2Select } from "@/features/exam2/Exam2Select";
import { getCases } from "@/features/exam2/server";

// 事例の一覧はビルド時に取得して静的に生成する。取得に失敗したらビルドが失敗する
export default async function Exam2Page() {
  const cases = await getCases();
  return (
    <>
      <AppHeader />
      <Exam2Select cases={cases} />
    </>
  );
}
