import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { cn } from "@/lib/utils";
import type { Rating, ScoringResult } from "./types";

const RATING_VIEW: Record<Rating, { mark: string; text: string; className: string }> = {
  good: { mark: "◎", text: "良い", className: "bg-success-soft text-success" },
  fair: { mark: "○", text: "おおむね良い", className: "bg-accent text-accent-foreground" },
  poor: { mark: "△", text: "要改善", className: "bg-incorrect-soft text-incorrect" },
};

/** AI 採点結果の表示。解答画面と採点履歴で共通に使う。 */
export function ScoringResultCard({ result }: { result: ScoringResult }) {
  return (
    <Card aria-label="採点結果" className="border-2 border-primary">
      <CardContent className="flex flex-col gap-4">
        <div className="flex items-start justify-between">
          <div className="flex flex-col gap-1">
            <span className="text-sm font-bold text-primary">AI 採点結果</span>
            <span className="text-2xl font-bold">
              {result.score}
              <span className="text-base text-muted-foreground">
                {" "}
                / {result.maxScore}点
              </span>
            </span>
          </div>
          <Badge variant="outline">参考評価</Badge>
        </div>
        <Progress value={result.score} max={result.maxScore} aria-label="得点" />

        <div className="flex flex-col gap-2">
          <h3 className="text-base font-semibold">観点別の評価</h3>
          <ul className="flex flex-col">
            {result.criteria.map((c) => {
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
          <p className="text-base leading-8">{result.comment}</p>
        </div>

        <div className="flex flex-col gap-2">
          <h3 className="text-base font-semibold">改善のヒント</h3>
          <ul className="list-disc pl-5 text-base leading-8">
            {result.hints.map((h) => (
              <li key={h}>{h}</li>
            ))}
          </ul>
        </div>
      </CardContent>
    </Card>
  );
}
