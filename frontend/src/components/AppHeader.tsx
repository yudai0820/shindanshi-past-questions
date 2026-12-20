"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { MenuIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { cn } from "@/lib/utils";
import {
  MENU_CLOSED,
  MENU_ITEMS,
  closeMenu,
  isAvailable,
  isCurrent,
  menuButtonLabel,
  toggleMenu,
  type MenuState,
} from "@/lib/nav";

export function AppHeader() {
  const pathname = usePathname();
  const [menu, setMenu] = useState<MenuState>(MENU_CLOSED);
  return (
    <header className="border-b border-border bg-card">
      {/* スマホファースト：PC でもスマホと同じ幅・同じメニューで表示する */}
      <div className="mx-auto flex h-14 w-full max-w-md items-center justify-between gap-x-4 px-4">
        <Link
          href="/"
          className="flex min-h-11 items-center text-base font-bold text-foreground"
        >
          中小企業診断士試験対策
        </Link>

        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="size-11"
          aria-label={menuButtonLabel(menu)}
          aria-expanded={menu.open}
          onClick={() => setMenu(toggleMenu(menu))}
        >
          <MenuIcon aria-hidden="true" />
        </Button>
        <Sheet
          open={menu.open}
          onOpenChange={(open) => setMenu(open ? { open } : closeMenu())}
        >
          <SheetContent side="right">
            <SheetHeader>
              <SheetTitle>メニュー</SheetTitle>
              <SheetDescription className="sr-only">
                ログインと学習履歴は 1/5 にリリース予定です
              </SheetDescription>
            </SheetHeader>
            <nav aria-label="メニュー" className="flex flex-col px-4">
              {MENU_ITEMS.map((item) => {
                // 未提供の項目は押せない状態で表示し、リリース予定を添える
                if (!isAvailable(item)) {
                  return (
                    <span
                      key={item.href}
                      aria-disabled="true"
                      className="flex min-h-11 items-center justify-between gap-2 border-b border-border text-base text-muted-foreground"
                    >
                      {item.label}
                      <Badge variant="secondary">{item.release}</Badge>
                    </span>
                  );
                }
                const current = isCurrent(pathname, item.href);
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    aria-current={current ? "page" : undefined}
                    onClick={() => setMenu(closeMenu())}
                    className={cn(
                      "flex min-h-11 items-center border-b border-border text-base",
                      current ? "font-bold text-primary" : "text-foreground",
                    )}
                  >
                    {item.label}
                  </Link>
                );
              })}
            </nav>
          </SheetContent>
        </Sheet>

      </div>
    </header>
  );
}
