"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { BookOpenIcon, LibraryBigIcon } from "lucide-react";
import { cn } from "@/lib/utils";

const links = [
  { href: "/", label: "Dashboard" },
  { href: "/books", label: "Books" },
  { href: "/authors", label: "Authors" },
  { href: "/members", label: "Members" },
  { href: "/loans", label: "Loans" },
];

export function SiteHeader() {
  const pathname = usePathname();

  return (
    <header className="sticky top-0 z-40 border-b bg-background/80 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      <div className="mx-auto flex h-14 w-full max-w-6xl items-center gap-6 px-4 sm:px-6 lg:px-8">
        <Link
          href="/"
          className="flex items-center gap-2 font-semibold tracking-tight"
        >
          <span className="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <LibraryBigIcon className="size-4.5" aria-hidden="true" />
          </span>
          <span className="hidden sm:inline">Library</span>
        </Link>

        <nav aria-label="Main navigation" className="flex items-center gap-1">
          {links.map((link) => {
            const active =
              link.href === "/"
                ? pathname === "/"
                : pathname === link.href || pathname.startsWith(`${link.href}/`);

            return (
              <Link
                key={link.href}
                href={link.href}
                aria-current={active ? "page" : undefined}
                className={cn(
                  "rounded-md px-3 py-1.5 text-sm font-medium transition-colors",
                  active
                    ? "bg-muted text-foreground"
                    : "text-muted-foreground hover:bg-muted/60 hover:text-foreground",
                )}
              >
                {link.label}
              </Link>
            );
          })}
        </nav>

        <div className="ml-auto hidden items-center gap-1.5 text-xs text-muted-foreground md:flex">
          <BookOpenIcon className="size-3.5" aria-hidden="true" />
          <span>Library Management</span>
        </div>
      </div>
    </header>
  );
}
