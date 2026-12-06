// ナビの href が現在のパスに該当するか（配下のパスも現在地として扱う）
export function isCurrent(pathname: string, href: string): boolean {
  return pathname === href || pathname.startsWith(`${href}/`);
}
