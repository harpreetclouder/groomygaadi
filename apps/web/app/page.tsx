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
    <div className="flex flex-wrap items-end justify-between gap-4 border-b border-line pb-3">
      <h2 id={id} className="type-display-s">
        <span className="type-readout-s mr-3 align-middle text-fg-accent">{index}</span>
        <TypewriterText text={title} speedMs={22} />
      </h2>
      {action}
    </div>
  );
}

const heroHighlights = [
  {
    text: "Doorstep Mechanic in South Bangalore",
    icon: (
      <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-4 w-4 text-fg-accent" aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M12.5 4.5a3.5 3.5 0 0 0-4.4 4.4l-4.6 4.6a1.4 1.4 0 1 0 2 2l4.6-4.6a3.5 3.5 0 0 0 4.4-4.4l-2 2-2-2 2-2Z" />
      </svg>
    ),
  },
  {
    text: "Upfront Price Before You Commit",
    icon: (
      <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-4 w-4 text-fg-accent" aria-hidden="true">
        <circle cx="10" cy="10" r="7.25" />
        <path strokeLinecap="round" strokeLinejoin="round" d="M7.25 10.25 9.1 12.1 13 8.2" />
      </svg>
    ),
  },
  {
    text: "Zero Extra Work Without Your Approval",
    icon: (
      <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-4 w-4 text-fg-accent" aria-hidden="true">
        <path strokeLinecap="round" strokeLinejoin="round" d="M10 2.75 4 5.25v4.5c0 3.7 2.55 6.8 6 7.5 3.45-.7 6-3.8 6-7.5v-4.5l-6-2.5Z" />
      </svg>
    ),
  },
  {
    text: "Workshop Pickup When a Lift Is Needed",
    icon: (
      <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth="1.75" className="h-4 w-4 text-fg-accent" aria-hidden="true">
        <rect x="3" y="5" width="14" height="10" rx="2" />
        <path strokeLinecap="round" d="M7 15v1.5M13 15v1.5" />
      </svg>
    ),
  },
];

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
      <section className="relative overflow-hidden pt-10 md:pt-16">
        <div aria-hidden="true" className="hero-grid-bg pointer-events-none absolute -inset-x-8 -top-8 bottom-0 opacity-80" />
        <div className="relative grid gap-10 md:grid-cols-[1.15fr_1fr] md:items-center">
          <div className="flex flex-col gap-6">
            <p className="type-label inline-flex w-fit items-center gap-2 rounded-full border border-line bg-surface/80 px-3 py-1 text-fg-accent">
              <span className="h-1.5 w-1.5 rounded-full bg-accent" aria-hidden="true" />
              South Bangalore · Doorstep car service
            </p>
            <h1 className="type-display-xl">
              <TypewriterText text="Your car," speedMs={28} immediate cursor={false} />{" "}
              <span className="hero-highlight-box inline-block rounded-xs px-2.5 py-0.5 text-fg-accent">
                <TypewriterText text="serviced" speedMs={32} delayMs={260} immediate cursor={false} />
              </span>
              <br />
              <span className="relative inline-block pb-2">
                <TypewriterText text="at your door." speedMs={28} delayMs={560} immediate />
                <span
                  aria-hidden="true"
                  className="absolute inset-x-0 bottom-0 h-0 border-b-2 border-dashed border-accent/80"
                />
              </span>
            </h1>
            <ul className="flex flex-col gap-3 pt-1">
              {heroHighlights.map((item, idx) => (
                <li key={item.text} className="flex items-center gap-3 type-body font-medium text-fg">
                  <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full border border-line bg-surface">
                    {item.icon}
                  </span>
                  <TypewriterText text={item.text} speedMs={14} delayMs={750 + idx * 140} immediate cursor={false} />
                </li>
              ))}
            </ul>
            <div className="flex flex-wrap items-center gap-4 pt-2">
              <Link
                href="/services"
                className="glow-cta inline-flex h-control-l items-center gap-2 rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent transition-all hover:bg-accent-hover focus-visible:focus-ring"
              >
                Explore services
                <span aria-hidden="true">→</span>
              </Link>
              <Link
                href="#how"
                className="inline-flex h-control-l items-center gap-2 rounded-xs border border-line bg-surface/60 px-5 type-body font-semibold text-fg transition-colors hover:border-line-emphasis focus-visible:focus-ring"
              >
                See how it works
              </Link>
            </div>
            <p className="type-body-s text-fg-tertiary">Online booking is not open yet. You can browse services and prices now.</p>
          </div>
          <HeroElevation />
        </div>
      </section>

      <ScrollReveal>
        <figure className="mt-10 md:mt-16">
          <div className="relative aspect-[4/5] overflow-hidden rounded-s border border-line bg-surface-sunken md:aspect-[21/9]">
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
        <ol className="mt-6 grid gap-4 md:grid-cols-4">
          {steps.map((step, i) => (
            <ScrollReveal key={step.title} delayMs={i * 90}>
              <li className="flex h-full flex-col gap-3 rounded-s border border-line bg-surface p-5">
                <span className="type-readout-m text-fg-accent">0{i + 1}</span>
                <h3 className="type-title-s">
                  <TypewriterText text={step.title} speedMs={18} delayMs={i * 80} cursor={false} />
                </h3>
                <p className="type-body-s text-fg-secondary">
                  <TypewriterText text={step.body} speedMs={10} delayMs={160 + i * 80} cursor={false} />
                </p>
              </li>
            </ScrollReveal>
          ))}
        </ol>
      </section>

      <section aria-labelledby="services" className="mt-section">
        <SectionHead
          index="02"
          id="services"
          title="Services"
          action={
            <Link href="/services" className="type-body-s font-semibold text-fg-accent underline underline-offset-4 focus-visible:focus-ring">
              All services →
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
          <ul className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {categories.map((category, idx) => (
              <ScrollReveal key={category.id} delayMs={(idx % 3) * 80}>
                <li className="h-full">
                  <Link
                    href={servicesHref({ category: category.id })}
                    className="group flex h-full flex-col gap-2 rounded-s border border-line bg-surface p-5 transition-colors hover:border-accent/60 hover:bg-surface-sunken focus-visible:focus-ring"
                  >
                    <h3 className="type-title-s group-hover:text-fg-accent">
                      <TypewriterText text={category.name} speedMs={18} cursor={false} />
                    </h3>
                    {category.description ? (
                      <p className="type-body-s text-fg-secondary">
                        <TypewriterText text={category.description} speedMs={9} delayMs={120} cursor={false} />
                      </p>
                    ) : null}
                  </Link>
                </li>
              </ScrollReveal>
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="pricing" className="mt-section grid gap-8 md:grid-cols-2">
        <ScrollReveal>
          <div className="flex h-full flex-col gap-4 rounded-s border border-line bg-surface p-6">
            <SectionHead index="03" id="pricing" title="Pricing you can check" />
            <ul className="flex flex-col gap-3">
              <li className="type-body text-fg-secondary">
                <TypewriterText text="The price is shown before you commit." speedMs={14} cursor={false} />
              </li>
              <li className="type-body text-fg-secondary">
                <TypewriterText text="Extra work is quoted separately and needs your approval." speedMs={14} delayMs={150} cursor={false} />
              </li>
              <li className="type-body text-fg-secondary">
                <TypewriterText text="Tax is shown separately from the service price." speedMs={14} delayMs={300} cursor={false} />
              </li>
            </ul>
          </div>
        </ScrollReveal>
        <ScrollReveal delayMs={120}>
          <div className="flex h-full flex-col gap-4 rounded-s border border-line bg-surface p-6">
            <SectionHead index="04" id="reviews" title="Reviews" />
            <p className="type-readout-m text-fg-accent">
              <TypewriterText text="Published reviews: 0" speedMs={20} cursor={false} />
            </p>
            <p className="type-body text-fg-secondary">
              <TypewriterText
                text="We are new in South Bangalore, so there are no reviews to show yet. When they arrive, only reviews from completed, paid bookings appear here, unedited."
                speedMs={10}
                delayMs={180}
                cursor={false}
              />
            </p>
          </div>
        </ScrollReveal>
      </section>
    </div>
  );
}
