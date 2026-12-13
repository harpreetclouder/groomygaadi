"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useState } from "react";
import { ThemeToggle } from "@groomygaadi/ui";
import { Wordmark } from "./wordmark";

const navItems = [
  { href: "/services", label: "Services" },
  { href: "/#how", label: "How it works" },
  { href: "/#why", label: "Why GroomyGaadi" },
  { href: "/#areas", label: "Service areas" },
];

export function SiteHeader() {
  const pathname = usePathname();
  const [menuOpen, setMenuOpen] = useState(false);

  const linkClass = (href: string) => {
    const active = href !== "/" && !href.startsWith("/#") && pathname?.startsWith(href);
    return `type-body-s whitespace-nowrap font-semibold rounded-xs underline-offset-4 transition-colors focus-visible:focus-ring ${
      active ? "text-fg-accent underline" : "text-fg hover:text-fg-accent hover:underline"
    }`;
  };

  return (
    <header className="sticky top-0 z-30 border-b border-line/80 bg-canvas/80 backdrop-blur-md">
      <div className="mx-auto flex h-header w-full max-w-[88rem] items-center justify-between gap-4 px-margin">
        <Link href="/" className="w-[min(232px,46vw)] min-w-0 shrink rounded-xs focus-visible:focus-ring" aria-label="GroomyGaadi home">
          <Wordmark />
        </Link>

        <nav aria-label="Primary" className="hidden items-center gap-4 whitespace-nowrap lg:flex xl:gap-6">
          {navItems.map((item) => (
            <Link key={item.href} href={item.href} className={linkClass(item.href)}>
              {item.label}
            </Link>
          ))}
        </nav>

        <div className="flex items-center gap-3">
          <ThemeToggle />
          <Link
            href="/account"
            className={`hidden sm:inline-flex ${linkClass("/account")}`}
          >
            Account
          </Link>
          <Link
            href="/services"
            className="hidden h-control-m items-center rounded-xs border border-accent-edge bg-accent px-4 type-body-s font-semibold text-fg-on-accent transition-colors hover:bg-accent-hover focus-visible:focus-ring sm:inline-flex"
          >
            Book a service
          </Link>
          <button
            type="button"
            aria-label={menuOpen ? "Close menu" : "Open menu"}
            aria-expanded={menuOpen}
            onClick={() => setMenuOpen((o) => !o)}
            className="inline-flex h-9 w-9 items-center justify-center rounded-xs border border-line bg-surface text-fg focus-visible:focus-ring lg:hidden"
          >
            <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-4 w-4" aria-hidden="true">
              {menuOpen ? (
                <path strokeLinecap="round" d="M5 5l10 10M15 5 5 15" />
              ) : (
                <path strokeLinecap="round" d="M3.5 6h13M3.5 10h13M3.5 14h13" />
              )}
            </svg>
          </button>
        </div>
      </div>

      {menuOpen ? (
        <nav aria-label="Mobile" className="border-t border-line bg-surface px-margin py-4 lg:hidden">
          <div className="flex flex-col gap-3">
            {navItems.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setMenuOpen(false)}
                className={`py-1 ${linkClass(item.href)}`}
              >
                {item.label}
              </Link>
            ))}
            <div className="mt-2 flex flex-wrap items-center gap-3 border-t border-line pt-3">
              <Link
                href="/account"
                onClick={() => setMenuOpen(false)}
                className="inline-flex h-control-m items-center rounded-xs border border-line-strong px-4 type-body-s font-semibold text-fg focus-visible:focus-ring"
              >
                Sign in / Account
              </Link>
              <Link
                href="/services"
                onClick={() => setMenuOpen(false)}
                className="inline-flex h-control-m items-center rounded-xs border border-accent-edge bg-accent px-4 type-body-s font-semibold text-fg-on-accent focus-visible:focus-ring"
              >
                Book a service
              </Link>
            </div>
          </div>
        </nav>
      ) : null}
    </header>
  );
}
