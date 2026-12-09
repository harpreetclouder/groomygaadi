import Link from "next/link";
import { ThemeToggle } from "./theme-toggle";
import { Wordmark } from "./wordmark";

const linkClass = "type-body-s font-semibold text-fg underline-offset-4 hover:underline focus-visible:focus-ring rounded-xs";

export function SiteHeader() {
  return (
    <header className="sticky top-0 z-30 border-b border-line bg-canvas/95 backdrop-blur-sm">
      <div className="mx-auto flex h-header w-full max-w-content items-center justify-between px-margin">
        <Link href="/" className="rounded-xs focus-visible:focus-ring" aria-label="GroomyGaadi home">
          <Wordmark className="text-[1.125rem]" />
        </Link>
        <div className="flex items-center gap-4">
          <nav aria-label="Primary" className="flex items-center gap-5">
            <Link href="/services" className={linkClass}>
              Services
            </Link>
            <Link href="/account" className={linkClass}>
              Account
            </Link>
          </nav>
          <ThemeToggle />
        </div>
      </div>
    </header>
  );
}
