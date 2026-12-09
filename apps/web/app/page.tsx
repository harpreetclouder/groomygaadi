import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import type { ReactNode } from "react";
import { Notice } from "@groomygaadi/ui";
import { HeroElevation } from "@/components/hero-elevation";
import { DrawLine, ImageMaskReveal, ScrollReveal, ScrollRevealText } from "@/components/scroll-reveal-text";
import { loadCategories, servicesHref } from "@/lib/catalogue";

export const metadata: Metadata = {
  title: "Car care, without the garage visit",
  description:
    "Doorstep car service in South Bangalore. Verified mechanics at your doorstep, transparent estimates before work begins, and every service tracked from arrival to delivery.",
};

function SectionHead({
  index,
  id,
  title,
  action,
}: {
  index: string;
  id: string;
  title: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <h2 id={id} className="type-display-s flex items-baseline gap-3">
          <span className="type-readout-s text-fg-accent">
            <ScrollRevealText text={index} mode="number" speedMs={420} />
          </span>
          <ScrollRevealText text={title} mode="line" speedMs={80} />
        </h2>
        {action}
      </div>
      <DrawLine />
    </div>
  );
}

const steps = [
  {
    index: "01",
    title: "Pick your car and service",
    body: "Choose your model to see the price for your car before you commit to anything.",
  },
  {
    index: "02",
    title: "A mechanic comes to you",
    body: "Routine services happen at your doorstep. When a lift or workshop bay is required, we tell you upfront.",
  },
  {
    index: "03",
    title: "Inspected, then quoted",
    body: "The mechanic inspects the vehicle on arrival and itemizes any additional work with its exact price.",
  },
  {
    index: "04",
    title: "You approve each extra",
    body: "Nothing beyond the agreed scope starts without your explicit approval. Every milestone is logged.",
  },
];

const principles = [
  {
    code: "SCOPE",
    title: "Estimate before wrench",
    body: "Base pricing is tied to your exact car model before booking. No surprise labor multipliers after disassembly.",
  },
  {
    code: "APPROVAL",
    title: "Line-item sign-off",
    body: "If inspection uncovers worn pads or a leaking hose, it is quoted separately. You approve or decline each item.",
  },
  {
    code: "PARTS",
    title: "Verifiable consumables",
    body: "Oil grades, filters, and replacement parts are listed by specification on your job sheet—never bundled as generic sundries.",
  },
  {
    code: "TRACE",
    title: "Arrival to delivery log",
    body: "Every visit is tracked from mechanic dispatch through inspection, work, and handover so you always know the status.",
  },
];

const launchZones = [
  "Jayanagar",
  "JP Nagar",
  "BTM Layout",
  "Koramangala",
  "HSR Layout",
  "Banashankari",
  "Bannerghatta Road",
  "Electronic City",
];

export default async function HomePage() {
  const categories = await loadCategories();

  return (
    <div className="flex flex-col">
      <section className="relative overflow-hidden pt-10 md:pt-16">
        <div
          aria-hidden="true"
          className="hero-grid-bg pointer-events-none absolute -inset-x-8 -top-8 bottom-0 opacity-80"
        />
        <div className="relative grid gap-10 md:grid-cols-[1.15fr_1fr] md:items-center">
          <div className="flex flex-col gap-6">
            <p className="type-label inline-flex w-fit items-center gap-2 rounded-xs border border-line bg-surface/85 px-3 py-1.5 text-fg-accent">
              <span className="h-1.5 w-1.5 rounded-full bg-accent" aria-hidden="true" />
              South Bangalore · Doorstep car service
            </p>

            <h1 className="type-display-xl">
              <ScrollRevealText text="Car care," mode="char" speedMs={24} immediate cursor={false} />
              <br />
              <span className="relative mt-1 inline-block pb-3">
                <span className="hero-highlight-box inline-block rounded-xs px-2.5 py-0.5 text-fg-accent">
                  <ScrollRevealText
                    text="without the garage visit."
                    mode="char"
                    speedMs={24}
                    delayMs={240}
                    immediate
                    cursor
                  />
                </span>
                <DrawLine dashed withDot delayMs={360} immediate className="absolute inset-x-0 bottom-0" />
              </span>
            </h1>

            <p className="type-body-l max-w-xl text-fg-secondary">
              <ScrollRevealText
                text="Verified mechanics at your doorstep. Transparent estimates before work begins. Every service tracked from arrival to delivery."
                mode="word"
                speedMs={26}
                delayMs={420}
                immediate
              />
            </p>

            <div className="flex flex-wrap items-center gap-4 pt-1">
              <Link
                href="/services"
                className="glow-cta inline-flex h-control-l items-center gap-2 rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent transition-all hover:bg-accent-hover focus-visible:focus-ring"
              >
                Book a service
                <span aria-hidden="true">→</span>
              </Link>
              <Link
                href="#how"
                className="inline-flex h-control-l items-center gap-2 rounded-xs border border-line bg-surface/70 px-5 type-body font-semibold text-fg transition-colors hover:border-line-emphasis focus-visible:focus-ring"
              >
                Explore how it works
              </Link>
            </div>

            <p className="type-body-s text-fg-tertiary">
              Online booking opens in a later release. Browse services and model pricing today.
            </p>
          </div>

          <HeroElevation />
        </div>
      </section>

      <figure className="mt-10 md:mt-16">
        <ImageMaskReveal>
          <div className="relative aspect-[4/5] overflow-hidden rounded-s border border-line bg-surface-sunken md:aspect-[21/9]">
            <Image
              src="/brand/hero-doorstep-service.jpg"
              alt="A mechanic kneels beside the front wheel of a parked silver hatchback on a Bangalore residential street, with a tool case on a mat."
              fill
              sizes="100vw"
              className="object-cover [object-position:68%_50%] md:[object-position:50%_50%]"
            />
          </div>
        </ImageMaskReveal>
        <figcaption className="type-caption mt-3 text-fg-tertiary">
          Illustrative photo. Not a specific vehicle or technician.
        </figcaption>
      </figure>

      <section aria-labelledby="how" className="mt-section">
        <SectionHead index="01" id="how" title="How a visit works" />
        <ol className="mt-6 grid gap-4 md:grid-cols-4">
          {steps.map((step, i) => (
            <ScrollReveal key={step.index} delayMs={i * 80}>
              <li className="flex h-full flex-col gap-3 rounded-s border border-line bg-surface p-5">
                <span className="type-readout-m text-fg-accent">
                  <ScrollRevealText text={step.index} mode="number" speedMs={380} delayMs={i * 70} />
                </span>
                <h3 className="type-title-s">{step.title}</h3>
                <p className="type-body-s text-fg-secondary">
                  <ScrollRevealText text={step.body} mode="word" speedMs={20} delayMs={100 + i * 70} />
                </p>
              </li>
            </ScrollReveal>
          ))}
        </ol>
      </section>

      <section aria-labelledby="why" className="mt-section">
        <SectionHead index="02" id="why" title="Why GroomyGaadi" />
        <ul className="mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {principles.map((item, i) => (
            <ScrollReveal key={item.code} delayMs={i * 80}>
              <li className="flex h-full flex-col gap-3 rounded-s border border-line bg-surface p-5">
                <span className="type-readout-s w-fit rounded-xs border border-line bg-surface-sunken px-2 py-0.5 text-fg-accent">
                  {item.code}
                </span>
                <h3 className="type-title-s">{item.title}</h3>
                <p className="type-body-s text-fg-secondary">
                  <ScrollRevealText text={item.body} mode="word" speedMs={18} delayMs={90 + i * 60} />
                </p>
              </li>
            </ScrollReveal>
          ))}
        </ul>
      </section>

      <section aria-labelledby="services" className="mt-section">
        <SectionHead
          index="03"
          id="services"
          title="Services"
          action={
            <Link
              href="/services"
              className="type-body-s font-semibold text-fg-accent underline underline-offset-4 focus-visible:focus-ring"
            >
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
                    <h3 className="type-title-s group-hover:text-fg-accent">{category.name}</h3>
                    {category.description ? (
                      <p className="type-body-s text-fg-secondary">
                        <ScrollRevealText text={category.description} mode="word" speedMs={16} delayMs={80} />
                      </p>
                    ) : null}
                  </Link>
                </li>
              </ScrollReveal>
            ))}
          </ul>
        )}
      </section>

      <section aria-labelledby="areas" className="mt-section">
        <SectionHead index="04" id="areas" title="Service areas" />
        <ScrollReveal>
          <div className="mt-6 grid gap-6 rounded-s border border-line bg-surface p-6 md:grid-cols-[1.2fr_1fr] md:items-start">
            <div className="flex flex-col gap-3">
              <p className="type-readout-s text-fg-accent">LAUNCH COVERAGE · SOUTH BANGALORE</p>
              <p className="type-body text-fg-secondary">
                <ScrollRevealText
                  text="We are launching across South Bangalore neighbourhoods first so doorstep arrival windows stay tight and predictable."
                  mode="word"
                  speedMs={20}
                />
              </p>
              <p className="type-body-s text-fg-tertiary">
                Online booking opens in a later release. You can inspect service scopes and vehicle pricing now.
              </p>
            </div>
            <ul className="grid grid-cols-2 gap-2.5">
              {launchZones.map((zone) => (
                <li
                  key={zone}
                  className="type-readout-s flex items-center gap-2 rounded-xs border border-line bg-surface-sunken px-3 py-2 text-fg"
                >
                  <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-accent" aria-hidden="true" />
                  {zone}
                </li>
              ))}
            </ul>
          </div>
        </ScrollReveal>
      </section>

      <section aria-labelledby="pricing" className="mt-section grid gap-8 md:grid-cols-2">
        <ScrollReveal>
          <div className="flex h-full flex-col gap-4 rounded-s border border-line bg-surface p-6">
            <SectionHead index="05" id="pricing" title="Pricing you can check" />
            <ul className="flex flex-col gap-3">
              <li className="type-body text-fg-secondary">
                <ScrollRevealText text="The price is shown before you commit." mode="word" speedMs={22} />
              </li>
              <li className="type-body text-fg-secondary">
                <ScrollRevealText
                  text="Extra work is quoted separately and needs your approval."
                  mode="word"
                  speedMs={22}
                  delayMs={120}
                />
              </li>
              <li className="type-body text-fg-secondary">
                <ScrollRevealText
                  text="Tax is shown separately from the service price."
                  mode="word"
                  speedMs={22}
                  delayMs={240}
                />
              </li>
            </ul>
          </div>
        </ScrollReveal>

        <ScrollReveal delayMs={100}>
          <div className="flex h-full flex-col gap-4 rounded-s border border-line bg-surface p-6">
            <SectionHead index="06" id="reviews" title="Reviews" />
            <p className="type-readout-m text-fg-accent">
              Published reviews:{" "}
              <ScrollRevealText text="0" mode="number" speedMs={300} />
            </p>
            <p className="type-body text-fg-secondary">
              <ScrollRevealText
                text="We are new in South Bangalore, so there are no reviews to show yet. When they arrive, only reviews from completed, paid bookings appear here, unedited."
                mode="word"
                speedMs={18}
                delayMs={120}
              />
            </p>
          </div>
        </ScrollReveal>
      </section>
    </div>
  );
}
