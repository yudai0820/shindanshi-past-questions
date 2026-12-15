import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { getSubjects, getYearsBySubject } from "../exam1/server";
import { buildSubjectCards } from "./subjectCards";

// サーバーで取得済み（キャッシュ）の HTML として返す
export async function Exam1Subjects() {
  let cards;
  try {
    const subjects = await getSubjects();
    cards = buildSubjectCards(subjects, await getYearsBySubject(subjects));
  } catch {
    return (
      <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
    );
  }
  return (
    <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
      {cards.map((c) => (
        <li key={c.id}>
          {c.href ? (
            <Link href={c.href} className="block">
              <Card size="sm" className="min-h-11">
                <CardContent className="flex min-h-11 items-center">
                  <span className="font-medium text-primary">{c.name}</span>
                </CardContent>
              </Card>
            </Link>
          ) : (
            <Card size="sm" className="min-h-11" aria-disabled="true">
              <CardContent className="flex min-h-11 items-center justify-between gap-2">
                <span className="text-muted-foreground">{c.name}</span>
                <Badge variant="secondary">問題準備中</Badge>
              </CardContent>
            </Card>
          )}
        </li>
      ))}
    </ul>
  );
}
