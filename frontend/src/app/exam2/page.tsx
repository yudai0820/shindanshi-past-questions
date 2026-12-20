import { AppHeader } from "@/components/AppHeader";
import { Exam2CaseSelect } from "@/features/exam2/Exam2Select";

// 事例Ⅰ〜Ⅳのカードを並べる。押すとその事例の年度一覧（/exam2/[caseNumber]）へ進む
export default function Exam2Page() {
  return (
    <>
      <AppHeader />
      <Exam2CaseSelect />
    </>
  );
}
