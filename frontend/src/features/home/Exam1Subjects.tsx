"use client";

import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { getSubjects, getYears } from "../exam1/api";
import { useLoad } from "../exam1/useLoad";
import { buildSubjectCards } from "./subjectCards";

async function loadCards() {
  const subjects = await getSubjects();
  const entries = await Promise.all(
    subjects.map(async (s) => {
      try {
        return [s.id, await getYears(s.id)] as const;
      } catch {
        return [s.id, null] as const;
      }
    }),
  );
  return buildSubjectCards(subjects, Object.fromEntries(entries));
}

export function Exam1Subjects() {
  const state = useLoad("home/subjects", loadCards);

  if (state.status === "loading") {
    return (
      <p role="status" className="text-muted-foreground">
        読み込み中です…
      </p>
    );
  }
  if (state.status === "error") {
    return (
      <p role="alert">科目を取得できませんでした。時間をおいてやり直してください。</p>
    );
  }
  return (
    <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
      {state.data.map((c) => (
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
