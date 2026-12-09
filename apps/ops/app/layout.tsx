import type { Metadata } from "next";
import type { ReactNode } from "react";
import { Archivo, Newsreader } from "next/font/google";
import { THEME_INIT_SCRIPT, ThemeProvider, ThemeToggle } from "@groomygaadi/ui";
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
  title: { default: "GroomyGaadi · Ops & Workshop", template: "%s · GroomyGaadi Ops" },
  description:
    "Operations and workshop control centre for GroomyGaadi. Scheduled across Sprints 2 and 4.",
};

const NAV_LINKS = [
  { label: "Overview", href: "#overview" },
  { label: "Bookings", href: "#bookings" },
  { label: "Dispatch", href: "#dispatch" },
  { label: "Workshop", href: "#workshop" },
] as const;

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html
      lang="en-IN"
      data-density="compact"
      suppressHydrationWarning
      className={`${newsreader.variable} ${archivo.variable}`}
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body className="flex min-h-dvh flex-col bg-canvas text-fg antialiased">
        <ThemeProvider>
          <header className="sticky top-0 z-20 border-b border-line bg-surface">
            <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-4 px-4 py-2">
              <div className="flex items-center gap-5">
                <span className="type-title-s font-semibold tracking-tight text-fg">
                  GroomyGaadi · Ops &amp; Workshop
                </span>
                <nav aria-label="Operations navigation" className="hidden items-center gap-1 sm:flex">
                  {NAV_LINKS.map((link) => (
                    <a
                      key={link.label}
                      href={link.href}
                      className="rounded-xs px-2.5 py-1.5 type-label text-fg-secondary hover:bg-surface-sunken hover:text-fg focus-visible:focus-ring"
                    >
                      {link.label}
                    </a>
                  ))}
                </nav>
              </div>
              <ThemeToggle />
            </div>
          </header>

          <main className="mx-auto flex w-full max-w-6xl flex-1 flex-col px-4 py-5">
            {children}
          </main>
        </ThemeProvider>
      </body>
    </html>
  );
}
