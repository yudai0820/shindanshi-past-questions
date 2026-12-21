"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { CircleUserRoundIcon, MenuIcon } from "lucide-react";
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
  LOGIN_ITEM,
  MENU_ITEMS,
  closeMenu,
  comingSoonNotice,
  isAvailable,
  isCurrent,
  menuButtonLabel,
  toggleMenu,
  type MenuState,
} from "@/lib/nav";

export function AppHeader() {
  const pathname = usePathname();
  const [menu, setMenu] = useState<MenuState>(MENU_CLOSED);
  // ログインは未提供のため、ユーザーアイコンを押すとリリース予定の吹き出しを出す
  const [loginNoticeOpen, setLoginNoticeOpen] = useState(false);
  const loginNotice = comingSoonNotice(LOGIN_ITEM);
  return (
    // スマホでスクロールしてもメニュー・ログインに届くよう、ヘッダーは上部に固定する
    <header className="sticky top-0 z-40 border-b border-border bg-card">
      {/* スマホファースト：PC でもスマホと同じ幅・同じメニューで表示する */}
      <div className="mx-auto flex h-14 w-full max-w-md items-center justify-between gap-x-4 px-4">
        <Link
          href="/"
          className="flex min-h-11 items-center text-base font-bold text-foreground"
        >
          中小企業診断士試験対策
        </Link>

        <div className="relative flex items-center gap-1">
          {/* ログイン（ユーザーアイコン）。提供後はログイン画面へのリンクにする */}
          {loginNotice ? (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="size-11"
              aria-label={LOGIN_ITEM.label}
              aria-expanded={loginNoticeOpen}
              aria-controls="login-notice"
              onClick={() => setLoginNoticeOpen((open) => !open)}
            >
              <CircleUserRoundIcon aria-hidden="true" className="size-6" />
            </Button>
          ) : (
            <Link
              href={LOGIN_ITEM.href}
              aria-label={LOGIN_ITEM.label}
              className="flex size-11 items-center justify-center rounded-lg text-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <CircleUserRoundIcon aria-hidden="true" className="size-6" />
            </Link>
          )}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-11"
            aria-label={menuButtonLabel(menu)}
            aria-expanded={menu.open}
            onClick={() => {
              setLoginNoticeOpen(false);
              setMenu(toggleMenu(menu));
            }}
          >
            <MenuIcon aria-hidden="true" />
          </Button>
          {/* 読み上げられるように常に置き、開いているときだけ中身を出す */}
          <p
            id="login-notice"
            role="status"
            className={cn(
              "absolute top-full right-0 z-10 mt-1 rounded-lg border border-border bg-popover px-3 py-2 text-sm whitespace-nowrap text-popover-foreground shadow-md",
              !(loginNotice && loginNoticeOpen) && "hidden",
            )}
          >
            {loginNotice && loginNoticeOpen ? loginNotice : null}
          </p>
        </div>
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
