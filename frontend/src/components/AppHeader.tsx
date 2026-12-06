"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { isCurrent } from "@/lib/nav";

const NAV_ITEMS = [
  { href: "/exam1", label: "1次試験" },
  { href: "/exam2", label: "2次試験" },
  { href: "/history", label: "学習履歴" },
];

export function AppHeader() {
  const pathname = usePathname();
  return (
    <header className="border-b border-border bg-card">
      <div className="mx-auto flex w-full max-w-[1120px] flex-wrap items-center justify-between gap-x-4 px-4 sm:px-6">
        <Link
          href="/"
          className="flex min-h-11 items-center text-base font-bold text-foreground"
        >
          診断士 過去問トレーニング
        </Link>
        <nav aria-label="メイン" className="flex flex-wrap gap-x-6">
          {NAV_ITEMS.map((item) => {
            const current = isCurrent(pathname, item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                aria-current={current ? "page" : undefined}
                className={cn(
                  "flex min-h-11 items-center text-sm",
                  current ? "font-bold text-primary" : "text-muted-foreground",
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
      </div>
    </header>
  );
}
