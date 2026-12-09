import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "GroomyGaadi Mechanic", template: "%s · GroomyGaadi Mechanic" },
  description: "Mechanic app for GroomyGaadi partners. Scheduled for Sprint 3.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en-IN">
      <body className="min-h-dvh bg-canvas text-fg antialiased">{children}</body>
    </html>
  );
}
