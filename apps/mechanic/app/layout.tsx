import type { Metadata } from "next";
import type { ReactNode } from "react";
import { Archivo, Newsreader } from "next/font/google";
import "./globals.css";

const newsreader = Newsreader({
  subsets: ["latin", "latin-ext"],
  axes: ["opsz"],
  style: ["normal", "italic"],
  variable: "--font-newsreader",
  display: "swap",
});

const archivo = Archivo({
  subsets: ["latin", "latin-ext"],
  axes: ["wdth"],
  variable: "--font-archivo",
  display: "swap",
});

export const metadata: Metadata = {
  title: { default: "GroomyGaadi · Mechanic", template: "%s · GroomyGaadi Mechanic" },
  description: "Outdoor high-contrast mechanic PWA for GroomyGaadi partners. Scheduled for Sprint 3.",
};

const NAV_ITEMS = [
  { label: "Jobs", href: "#jobs" },
  { label: "Inspections", href: "#inspections" },
  { label: "Profile", href: "#profile" },
] as const;

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html
      lang="en-IN"
      data-contrast="high"
      className={`${newsreader.variable} ${archivo.variable}`}
    >
      <body className="flex min-h-dvh flex-col bg-canvas text-fg antialiased">
        <header className="sticky top-0 z-20 border-b-2 border-line-strong bg-surface">
          <div className="mx-auto flex w-full max-w-2xl flex-wrap items-center justify-between gap-3 px-4 py-3">
            <div className="flex items-center gap-2">
              <span className="h-3 w-3 shrink-0 rounded-xs bg-accent" aria-hidden="true" />
              <span className="type-title-s font-semibold tracking-tight text-fg">
                GroomyGaadi · Mechanic
              </span>
            </div>
            <nav aria-label="Mechanic navigation" className="flex items-center gap-2">
              {NAV_ITEMS.map((item) => (
                <a
                  key={item.label}
                  href={item.href}
                  className="inline-flex min-h-[48px] items-center rounded-sm border-2 border-line-strong bg-canvas px-3.5 type-label text-fg focus-visible:focus-ring"
                >
                  {item.label}
                </a>
              ))}
            </nav>
          </div>
        </header>

        <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col px-4 py-6">
          {children}
        </main>
      </body>
    </html>
  );
}
