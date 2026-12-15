"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { MenuIcon } from "lucide-react";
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
  closeMenu,
  isCurrent,
  menuButtonLabel,
  toggleMenu,
  type MenuState,
} from "@/lib/nav";

const NAV_ITEMS = [
  { href: "/exam1", label: "1次試験" },
  { href: "/exam2", label: "2次試験" },
  { href: "/me", label: "学習履歴" },
];

export function AppHeader() {
  const pathname = usePathname();
  const [menu, setMenu] = useState<MenuState>(MENU_CLOSED);
  return (
    <header className="border-b border-border bg-card">
      <div className="mx-auto flex h-14 w-full max-w-[1120px] items-center justify-between gap-x-4 px-4 sm:px-6 md:h-auto md:flex-wrap">
        <Link
          href="/"
          className="flex min-h-11 items-center text-base font-bold text-foreground"
        >
          中小企業診断士試験対策
        </Link>

        {/* スマホ：ハンバーガーメニュー */}
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="size-11 md:hidden"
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
          <SheetContent side="right" className="md:hidden">
            <SheetHeader>
              <SheetTitle>メニュー</SheetTitle>
              <SheetDescription className="sr-only">
                移動先の画面を選んでください
              </SheetDescription>
            </SheetHeader>
            <nav aria-label="メニュー" className="flex flex-col px-4">
              {NAV_ITEMS.map((item) => {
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

        {/* PC：タブ */}
        <nav aria-label="メイン" className="hidden flex-wrap gap-x-6 md:flex">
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
