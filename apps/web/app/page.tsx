import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import type { ReactNode } from "react";
import { Notice } from "@groomygaadi/ui";
import { HeroElevation } from "@/components/hero-elevation";
import { ScrollReveal, TypewriterText } from "@/components/motion-reveal";
import { loadCategories, servicesHref } from "@/lib/catalogue";

export const metadata: Metadata = {
  title: "Car service at your door",
  description: "Doorstep car service in South Bangalore. See the price before you commit. No work starts without your approval.",
};

function SectionHead({ index, id, title, action }: { index: string; id: string; title: string; action?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-4 border-b-2 border-line-emphasis pb-3">
      <h2 id={id} className="type-display-s">
        <span className="type-readout-s mr-3 align-middle text-fg-tertiary">{index}</span>
        <TypewriterText text={title} speedMs={24} />
      </h2>
      {action}
    </div>
  );
}

const steps = [
  {
    title: "Pick your car and service",
    body: "Choose your model to see the price for your car, before you book anything.",
  },
  {
    title: "A mechanic comes to you",
    body: "Many services are done at your doorstep. Where a workshop is needed, we tell you before you book.",
  },
  {
    title: "Inspected, then quoted",
    body: "The mechanic checks the car and shows any extra work with its price.",
  },
  {
    title: "You approve each extra",
    body: "Nothing beyond the agreed scope starts without your approval.",
  },
];

export default async function HomePage() {
  const categories = await loadCategories();

  return (
    <div className="flex flex-col">
      <section className="grid gap-10 pt-10 md:grid-cols-[1.1fr_1fr] md:items-center md:pt-16">
        <div className="flex flex-col gap-6">
          <p className="type-label text-fg-accent">South Bangalore · Doorstep car service</p>
          <h1 className="type-display-xl">
            <TypewriterText text="Your car, serviced at your door." speedMs={30} immediate />
          </h1>
          <p className="type-body-l max-w-measure text-fg-secondary">
            A mechanic comes to you, or you drop the car at a workshop. You see the price before you commit, and no
            extra work starts without your approval.
          </p>
          <div className="flex flex-wrap items-center gap-4 pt-2">
            <Link
              href="/services"
              className="inline-flex h-control-l items-center border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent hover:bg-accent-hover focus-visible:focus-ring"
            >
              Explore services
            </Link>
            <Link
              href="/login"
              className="inline-flex h-control-l items-center border border-line-strong px-6 type-body font-semibold text-fg hover:border-line-emphasis focus-visible:focus-ring"
            >
              Sign in
            </Link>
          </div>
          <p className="type-body-s text-fg-tertiary">Online booking is not open yet. You can browse services and prices now.</p>
        </div>
        <HeroElevation />
      </section>

      <ScrollReveal>
        <figure className="mt-10 md:mt-16">
          <div className="relative aspect-[4/5] overflow-hidden border border-line bg-surface-sunken md:aspect-[21/9]">
            <Image
              src="/brand/hero-doorstep-service.jpg"
              alt="A mechanic kneels beside the front wheel of a parked silver hatchback on a Bangalore residential street, with a tool case on a mat."
              fill
              sizes="100vw"
              className="object-cover [object-position:68%_50%] md:[object-position:50%_50%]"
            />
          </div>
          <figcaption className="type-caption mt-3 text-fg-tertiary">Illustrative photo. Not a specific vehicle or technician.</figcaption>
        </figure>
      </ScrollReveal>

      <section aria-labelledby="how" className="mt-section">
        <SectionHead index="01" id="how" title="How a visit works" />
        <ScrollReveal delayMs={80}>
          <ol className="grid gap-px border border-line bg-line md:grid-cols-4">
          {steps.map((step, i) => (
            <li key={step.title} className="flex flex-col gap-3 bg-surface p-5">
              <span className="type-readout-m text-fg-tertiary">0{i + 1}</span>
              <h3 className="type-title-s">{step.title}</h3>
              <p className="type-body-s text-fg-secondary">{step.body}</p>
            </li>
          ))}
          </ol>
        </ScrollReveal>
      </section>

      <section aria-labelledby="services" className="mt-section">
        <SectionHead
          index="02"
          id="services"
          title="Services"
          action={
            <Link href="/services" className="type-body-s font-semibold underline underline-offset-4 focus-visible:focus-ring">
              All services
            </Link>
          }
        />
        {categories === null ? (
          <div className="mt-6">
            <Notice tone="critical">The service list is unavailable right now. Try again in a moment.</Notice>
          </div>
        ) : categories.length === 0 ? (
          <p className="type-body text-fg-secondary mt-6">No service categories are published yet.</p>
        ) : (
          <ul className="mt-6 grid gap-px border border-line bg-line sm:grid-cols-2 lg:grid-cols-3">
            {categories.map((category) => (
              <li key={category.id} className="bg-surface">
                <Link
                  href={servicesHref({ category: category.id })}
                  className="group flex h-full flex-col gap-2 p-5 hover:bg-surface-sunken focus-visible:focus-ring"
                >
                  <h3 className="type-title-s group-hover:underline">{category.name}</h3>
                  {category.description ? <p className="type-body-s text-fg-secondary">{category.description}</p> : null}
                </Link>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="pricing" className="mt-section grid gap-8 md:grid-cols-2">
        <div className="flex flex-col gap-4">
          <SectionHead index="03" id="pricing" title="Pricing you can check" />
          <ul className="flex flex-col gap-3">
            <li className="type-body text-fg-secondary">The price is shown before you commit.</li>
            <li className="type-body text-fg-secondary">Extra work is quoted separately and needs your approval.</li>
            <li className="type-body text-fg-secondary">Tax is shown separately from the service price.</li>
          </ul>
        </div>
        <div className="flex flex-col gap-4">
          <SectionHead index="04" id="reviews" title="Reviews" />
          <p className="type-readout-m">Published reviews: 0</p>
          <p className="type-body text-fg-secondary">
            We are new in South Bangalore, so there are no reviews to show yet. When they arrive, only reviews from
            completed, paid bookings appear here, unedited.
          </p>
        </div>
      </section>
    </div>
  );
}
