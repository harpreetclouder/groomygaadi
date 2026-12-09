import type { Metadata } from "next";
import type { ReactNode } from "react";
import { THEME_INIT_SCRIPT, ThemeProvider } from "@groomygaadi/ui";
import "./globals.css";
import { archivo, chivoMono, newsreader } from "./fonts";
import { SiteFooter } from "@/components/site-footer";
import { SiteHeader } from "@/components/site-header";
import { site } from "@/lib/site";

export const metadata: Metadata = {
  metadataBase: new URL(site.url),
  title: { default: site.name, template: `%s · ${site.name}` },
  description: site.description,
};

export default function RootLayout({ children }: { children: ReactNode }) {
  // Font variables go on <html> so the theme's --gg-font-* tokens resolve everywhere (DESIGN_SYSTEM §4.2).
  return (
    <html lang="en-IN" suppressHydrationWarning className={`${newsreader.variable} ${archivo.variable} ${chivoMono.variable}`}>
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body className="flex min-h-dvh flex-col bg-canvas text-fg antialiased transition-colors duration-200">
        <ThemeProvider>
          <a
            href="#main"
            className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-xs focus:bg-surface focus:px-4 focus:py-2 focus-visible:focus-ring"
          >
            Skip to content
          </a>
          <SiteHeader />
          <main id="main" className="mx-auto w-full max-w-content flex-1 px-margin pb-16">
            {children}
          </main>
          <SiteFooter />
        </ThemeProvider>
      </body>
    </html>
  );
}
