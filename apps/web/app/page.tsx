import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { Notice } from "@groomygaadi/ui";
import { ActionRail } from "@/components/action-rail";
import { DraftPricingNotice } from "@/components/draft-pricing-notice";
import { HomeHero } from "@/components/home-hero";
import {
  LazyHomeParallax,
  LazyImageMaskReveal,
  LazyRevealText,
  LazyScrollReveal,
} from "@/components/lazy-enhance";
import { LaunchBookingForm } from "@/components/launch-booking-form";
import { ReviewsSection } from "@/components/reviews-section";
import { loadCategories, loadServices, servicesHref } from "@/lib/catalogue";

export const metadata: Metadata = {
  title: "Car care, without the garage visit",
  description:
    "Doorstep car service in South Bangalore. Verified mechanics at your doorstep, transparent estimates before work begins, and every service tracked from arrival to delivery.",
};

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

function CheckRow({ children }: { children: string }) {
  return (
    <li className="benefit-pill type-body-s text-fg">
      <span className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-accent text-fg-on-accent" aria-hidden="true">
        ✓
      </span>
      <LazyRevealText text={children} mode="word" speedMs={28} />
    </li>
  );
}

export default async function HomePage() {
  const categories = await loadCategories();
  const services = await loadServices();

  return (
    <div className="home-bleed">
      <HomeHero />

      <section aria-labelledby="action" className="relative mx-auto w-full max-w-[88rem] px-margin pb-8 pt-6">
        <h2 id="action" className="type-display-m mb-8 text-center">
          <LazyRevealText text="See GroomyGaadi" mode="word" speedMs={32} />{" "}
          <span className="text-fg-accent">
            <LazyRevealText text="in action" mode="word" speedMs={32} delayMs={180} />
          </span>
        </h2>
        <ActionRail />
      </section>

      <section id="how" aria-labelledby="how-title" className="mx-auto grid w-full max-w-[88rem] items-center gap-10 px-margin py-20 lg:grid-cols-2 lg:gap-16">
        <LazyHomeParallax className="relative min-h-[28rem]">
          <LazyImageMaskReveal>
            <div className="relative aspect-[4/5] overflow-hidden rounded-[1.4rem] border border-line">
              <Image
                src="/brand/visit-doorstep-oil.jpg"
                alt="A mechanic pouring engine oil beside a silver hatchback at the customer's doorstep."
                fill
                sizes="(min-width: 1024px) 40vw, 100vw"
                className="object-cover"
              />
            </div>
          </LazyImageMaskReveal>
        </LazyHomeParallax>
        <LazyScrollReveal>
          <p className="type-readout-s text-fg-tertiary">
            <LazyRevealText text="01" mode="number" />
          </p>
          <h2 id="how-title" className="type-display-m mt-3 text-fg-accent">
            <LazyRevealText text="Doorstep Visit" mode="word" />
          </h2>
          <p className="type-body-l mt-3 max-w-md text-fg-secondary">
            <LazyRevealText
              text="Routine work happens where the car is parked. Lift or bay work is named before anyone arrives."
              mode="word"
              speedMs={26}
            />
          </p>
          <ul className="mt-7 flex flex-col gap-3">
            <CheckRow>Pick the car and see the model price</CheckRow>
            <CheckRow>A verified mechanic comes to you</CheckRow>
            <CheckRow>Workshop transfer only when needed</CheckRow>
          </ul>
        </LazyScrollReveal>
      </section>

      <section id="why" aria-labelledby="why-title" className="mx-auto grid w-full max-w-[88rem] items-center gap-10 px-margin py-20 lg:grid-cols-2 lg:gap-16">
        <LazyScrollReveal className="lg:order-1">
          <p className="type-readout-s text-fg-tertiary">
            <LazyRevealText text="02" mode="number" />
          </p>
          <h2 id="why-title" className="type-display-m mt-3 text-fg-accent">
            <LazyRevealText text="Estimate Board" mode="word" />
          </h2>
          <p className="type-body-l mt-3 max-w-md text-fg-secondary">
            <LazyRevealText
              text="The mechanic inspects on arrival. Extra work is itemised with its exact price, and nothing starts without your sign-off."
              mode="word"
              speedMs={26}
            />
          </p>
          <ul className="mt-7 flex flex-col gap-3">
            <CheckRow>Base scope priced before booking</CheckRow>
            <CheckRow>Line-item extras, approved one by one</CheckRow>
            <CheckRow>Oil, filters and parts listed by spec</CheckRow>
          </ul>
        </LazyScrollReveal>
        <LazyHomeParallax className="relative lg:order-2">
          <div className="relative mx-auto max-w-md rounded-[1.8rem] border-[8px] border-fg/15 bg-surface p-5 shadow-[0_24px_60px_-28px_rgb(0_0_0_/_0.5)]">
            <p className="type-label text-fg-accent">
              <LazyRevealText text="Estimate · draft" mode="word" />
            </p>
            <h3 className="type-title-m mt-2">
              <LazyRevealText text="Periodic service · hatchback" mode="word" />
            </h3>
            <ul className="mt-5 divide-y divide-line">
              {(
                [
                  ["Engine oil + filter", "In scope"],
                  ["Brake inspection", "In scope"],
                  ["Front pads 3.1 mm", "Needs approval"],
                ] as const
              ).map(([item, state]) => (
                <li key={item} className="flex items-center justify-between gap-4 py-3">
                  <span className="type-body-s">
                    <LazyRevealText text={item} mode="word" />
                  </span>
                  <span className={`type-caption ${state === "Needs approval" ? "text-fg-accent" : "text-fg-tertiary"}`}>
                    <LazyRevealText text={state} mode="word" />
                  </span>
                </li>
              ))}
            </ul>
            <p className="type-body-s mt-4 text-fg-secondary">
              <LazyRevealText
                text="Extra work stays quoted until you approve or decline it. The visit log keeps every decision."
                mode="word"
                speedMs={26}
              />
            </p>
          </div>
        </LazyHomeParallax>
      </section>

      <section aria-labelledby="track-title" className="mx-auto grid w-full max-w-[88rem] items-center gap-10 px-margin py-20 lg:grid-cols-2 lg:gap-16">
        <LazyHomeParallax>
          <div className="relative overflow-hidden rounded-[1.4rem] border border-line">
            <Image
              src="/brand/visit-arrive.jpg"
              alt="A mechanic arriving at the customer's gate with a closed tool case."
              width={1200}
              height={760}
              className="h-[22rem] w-full object-cover object-[center_28%] md:h-[26rem]"
            />
            <div className="absolute inset-x-4 bottom-4 rounded-s border border-line bg-surface/90 p-4 backdrop-blur-sm">
              <p className="type-readout-s text-fg-accent">
                <LazyRevealText text="MECHANIC ON THE WAY" mode="word" />
              </p>
              <p className="type-body-s mt-1 text-fg-secondary">
                <LazyRevealText text="Live pin appears after check-in, then drops once the visit ends." mode="word" speedMs={26} />
              </p>
            </div>
          </div>
        </LazyHomeParallax>
        <LazyScrollReveal>
          <p className="type-readout-s text-fg-tertiary">
            <LazyRevealText text="03" mode="number" />
          </p>
          <h2 id="track-title" className="type-display-m mt-3 text-fg-accent">
            <LazyRevealText text="Live Arrival" mode="word" />
          </h2>
          <p className="type-body-l mt-3 max-w-md text-fg-secondary">
            <LazyRevealText
              text="Assignment asks the mechanic to share location on check-in. Your dashboard then shows the live pin until arrival."
              mode="word"
              speedMs={26}
            />
          </p>
          <ul className="mt-7 flex flex-col gap-3">
            <CheckRow>Notified when a mechanic is assigned</CheckRow>
            <CheckRow>GPS only while on the way or arrived</CheckRow>
            <CheckRow>Handover logged after the work</CheckRow>
          </ul>
        </LazyScrollReveal>
      </section>

      <section aria-labelledby="compare" className="mx-auto w-full max-w-[88rem] px-margin py-16">
        <h2 id="compare" className="sr-only">
          Without and with GroomyGaadi
        </h2>
        <div className="relative grid gap-4 md:grid-cols-2">
          <LazyScrollReveal>
            <div className="h-full rounded-[1.3rem] border border-line bg-surface-sunken p-6 opacity-80">
              <p className="type-title-s text-fg-tertiary">
                <LazyRevealText text="Without GroomyGaadi" mode="word" />
              </p>
              <ul className="mt-5 flex flex-col gap-3">
                {["Unclear labour once the bonnet is open", "Waiting at a workshop for a routine job", "No live view of who is coming"].map(
                  (item) => (
                    <li key={item} className="flex items-start gap-3 type-body-s text-fg-secondary">
                      <span className="mt-0.5 text-fg-critical" aria-hidden="true">
                        ×
                      </span>
                      <LazyRevealText text={item} mode="word" speedMs={26} />
                    </li>
                  ),
                )}
              </ul>
            </div>
          </LazyScrollReveal>
          <LazyScrollReveal delayMs={90}>
            <div className="compare-win h-full rounded-[1.3rem] border bg-surface p-6">
              <p className="type-title-s text-fg">
                <LazyRevealText text="With GroomyGaadi" mode="word" />
              </p>
              <ul className="mt-5 flex flex-col gap-3">
                {["Model price before you commit", "Doorstep visit for routine service", "Live arrival after mechanic check-in"].map(
                  (item) => (
                    <li key={item} className="flex items-start gap-3 type-body-s text-fg">
                      <span className="mt-0.5 text-fg-accent" aria-hidden="true">
                        ✓
                      </span>
                      <LazyRevealText text={item} mode="word" speedMs={26} />
                    </li>
                  ),
                )}
              </ul>
            </div>
          </LazyScrollReveal>
          <span className="type-caption absolute left-1/2 top-1/2 hidden -translate-x-1/2 -translate-y-1/2 rounded-full border border-line bg-canvas px-2 py-1 text-fg-tertiary md:inline">
            vs
          </span>
        </div>
        <div className="mt-8 flex justify-center">
          <Link
            href="/services"
            className="glow-cta inline-flex h-control-l items-center gap-2 rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent hover:bg-accent-hover focus-visible:focus-ring"
          >
            <LazyRevealText text="Book a doorstep visit" mode="word" />
            <span aria-hidden="true">→</span>
          </Link>
        </div>
      </section>

      <section id="services" aria-labelledby="services-title" className="mx-auto w-full max-w-[88rem] px-margin py-16">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <h2 id="services-title" className="type-display-m">
            <LazyRevealText text="Services for" mode="word" />{" "}
            <span className="text-fg-accent">
              <LazyRevealText text="your car" mode="word" delayMs={120} />
            </span>
          </h2>
          <Link href="/services" className="type-body-s font-semibold text-fg-accent underline underline-offset-4 focus-visible:focus-ring">
            <LazyRevealText text="All services →" mode="word" />
          </Link>
        </div>
        <div className="mt-4">
          <DraftPricingNotice />
        </div>
        {categories === null ? (
          <div className="mt-6">
            <Notice tone="critical">The service list is unavailable right now. Try again in a moment.</Notice>
          </div>
        ) : categories.length === 0 ? (
          <p className="type-body mt-6 text-fg-secondary">
            <LazyRevealText text="No service categories are published yet." mode="word" />
          </p>
        ) : (
          <ol className="mt-8 divide-y divide-line border-y border-line">
            {categories.map((category, index) => (
              <li key={category.id}>
                <Link
                  href={servicesHref({ category: category.id })}
                  className="group grid gap-2 py-6 transition-colors hover:bg-surface-sunken/60 focus-visible:focus-ring md:grid-cols-[4rem_1fr_auto] md:items-baseline md:gap-6"
                >
                  <span className="type-readout-s text-fg-accent">
                    <LazyRevealText text={String(index + 1).padStart(2, "0")} mode="number" />
                  </span>
                  <span>
                    <span className="type-display-s block group-hover:text-fg-accent">
                      <LazyRevealText text={category.name} mode="word" />
                    </span>
                    {category.description ? (
                      <span className="type-body-s mt-1 block max-w-2xl text-fg-secondary">
                        <LazyRevealText text={category.description} mode="word" speedMs={24} />
                      </span>
                    ) : null}
                  </span>
                  <span className="type-body-s font-semibold text-fg-tertiary group-hover:text-fg-accent">
                    <LazyRevealText text="Open →" mode="word" />
                  </span>
                </Link>
              </li>
            ))}
          </ol>
        )}
      </section>

      <section id="areas" aria-labelledby="areas-title" className="mx-auto w-full max-w-[88rem] px-margin py-16">
        <p className="type-readout-s text-fg-accent">
          <LazyRevealText text="Launch coverage" mode="word" />
        </p>
        <h2 id="areas-title" className="type-display-m mt-3">
          <LazyRevealText text="South Bangalore," mode="word" />{" "}
          <span className="text-fg-accent">
            <LazyRevealText text="first" mode="word" delayMs={140} />
          </span>
        </h2>
        <p className="type-body-l mt-4 max-w-2xl text-fg-secondary">
          <LazyRevealText text="Doorstep windows stay tight because the launch map is small on purpose." mode="word" speedMs={26} />
        </p>
        <ul className="mt-8 flex flex-wrap gap-2.5">
          {launchZones.map((zone) => (
            <li key={zone} className="type-readout-s rounded-xs border border-line bg-surface px-3 py-2">
              <LazyRevealText text={zone} mode="word" />
            </li>
          ))}
        </ul>
      </section>

      <section aria-labelledby="pricing" className="mx-auto grid w-full max-w-[88rem] gap-10 px-margin py-16 md:grid-cols-[1.1fr_0.9fr]">
        <div>
          <p className="type-readout-s text-fg-accent">
            <LazyRevealText text="05" mode="number" />
          </p>
          <h2 id="pricing" className="type-display-m mt-3">
            <LazyRevealText text="Pricing you can" mode="word" />{" "}
            <span className="text-fg-accent">
              <LazyRevealText text="check" mode="word" delayMs={120} />
            </span>
          </h2>
          <ul className="mt-6 flex flex-col gap-3 type-body text-fg-secondary">
            <li>
              <LazyRevealText text="The price is shown before you commit." mode="word" speedMs={26} />
            </li>
            <li>
              <LazyRevealText text="Extra work is quoted separately and needs your approval." mode="word" speedMs={26} />
            </li>
            <li>
              <LazyRevealText text="Tax is shown separately from the service price." mode="word" speedMs={26} />
            </li>
          </ul>
        </div>
        <div>
          <p className="type-readout-s text-fg-accent">
            <LazyRevealText text="06" mode="number" />
          </p>
          <h2 id="reviews" className="type-display-m mt-3">
            <LazyRevealText text="Reviews" mode="word" />
          </h2>
          <p className="type-readout-m mt-4 text-fg-accent">
            Launch date: <LazyRevealText text="5 January 2027" mode="word" />
          </p>
          <div className="mt-4">
            <ReviewsSection />
          </div>
        </div>
      </section>

      <section id="launch" aria-labelledby="launch-title" className="mx-auto grid w-full max-w-[88rem] gap-10 px-margin py-16 lg:grid-cols-2">
        <div>
          <p className="type-readout-s text-fg-accent">Launch booking</p>
          <h2 id="launch-title" className="type-display-m mt-3">
            Book a service for 5 January 2027
          </h2>
          <p className="type-body mt-4 max-w-xl text-fg-secondary">
            Choose a date and arrival window, then fill this form. You get a flat ₹200 coupon, and the confirmation is emailed to you.
          </p>
        </div>
        <LaunchBookingForm services={(services ?? []).map((s) => ({ id: s.id, name: s.name }))} />
      </section>
    </div>
  );
}
