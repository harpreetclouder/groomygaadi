"use client";

import { Button } from "@groomygaadi/ui";

/** Catches render and data errors below the root layout. Offers a retry instead of a misleading message. */
export default function ErrorPage({ reset }: { error: Error & { digest?: string }; reset: () => void }) {
  return (
    <section className="flex flex-col gap-4 py-24">
      <p className="type-label text-fg-accent">Something went wrong</p>
      <h1 className="type-display-s">This page didn&apos;t load.</h1>
      <p className="type-body-l max-w-measure text-fg-secondary">Try again in a moment. If it keeps happening, come back later.</p>
      <div className="pt-2">
        <Button onClick={reset}>Try again</Button>
      </div>
    </section>
  );
}
