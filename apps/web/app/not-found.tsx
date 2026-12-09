import Link from "next/link";

export default function NotFound() {
  return (
    <section className="flex flex-col gap-4 py-24">
      <p className="type-label text-fg-accent">Not found</p>
      <h1 className="type-display-m">We couldn&apos;t find that page.</h1>
      <p className="type-body-l max-w-measure text-fg-secondary">
        The link may be out of date. You can browse services or go back to the home page.
      </p>
      <div className="flex gap-4 pt-2">
        <Link href="/services" className="type-body-s font-semibold underline underline-offset-4 focus-visible:focus-ring">
          Browse services
        </Link>
        <Link href="/" className="type-body-s font-semibold underline underline-offset-4 focus-visible:focus-ring">
          Home
        </Link>
      </div>
    </section>
  );
}
