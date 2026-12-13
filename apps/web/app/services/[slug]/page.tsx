import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Button, Notice } from "@groomygaadi/ui";
import { DraftPricingNotice } from "@/components/draft-pricing-notice";
import { isUuid, loadCategories, loadService, loadServices } from "@/lib/catalogue";
import { formatPaise } from "@/lib/money";

export const metadata: Metadata = {
  title: "Service details",
};

// Interim visit photos, keyed by catalogue slug. Portrait masters are 819×1024 until hires land.
type ServicePhoto = { src: string; alt: string; width: number; height: number };
const SERVICE_PHOTOS: Partial<Record<string, ServicePhoto>> = {
  "basic-periodic-service": {
    src: "/brand/visit-doorstep-oil.jpg",
    alt: "A mechanic pouring engine oil under an open bonnet during doorstep service.",
    width: 819,
    height: 1024,
  },
  "full-periodic-service": {
    src: "/brand/visit-doorstep-oil.jpg",
    alt: "A mechanic pouring engine oil under an open bonnet during a full doorstep service.",
    width: 819,
    height: 1024,
  },
  "oil-filter-change": {
    src: "/brand/visit-doorstep-oil.jpg",
    alt: "A mechanic pouring engine oil through a funnel under an open bonnet.",
    width: 819,
    height: 1024,
  },
  "multipoint-inspection": {
    src: "/brand/visit-inspect-brakes.jpg",
    alt: "A mechanic measuring a front brake beside a silver hatchback.",
    width: 819,
    height: 1024,
  },
  "brake-inspection": {
    src: "/brand/visit-inspect-brakes.jpg",
    alt: "A mechanic measuring a front brake pad with a gauge beside a silver hatchback.",
    width: 819,
    height: 1024,
  },
  "pre-purchase-report": {
    src: "/brand/visit-inspect-brakes.jpg",
    alt: "A mechanic inspecting brakes as part of a used-car check.",
    width: 819,
    height: 1024,
  },
  "major-repair-diagnosis": {
    src: "/brand/visit-bay-pickup.jpg",
    alt: "A silver hatchback secured on a flatbed for workshop diagnosis.",
    width: 819,
    height: 1024,
  },
  "wheel-alignment-balancing": {
    src: "/brand/inspection-tyre-tread.jpg",
    alt: "Close view of a technician checking tyre tread depth with a gauge.",
    width: 819,
    height: 1024,
  },
};

type Params = Promise<{ slug: string }>;
type SearchParams = Promise<{ model?: string }>;

export default async function ServiceDetailPage({ params, searchParams }: { params: Params; searchParams: SearchParams }) {
  const { slug } = await params;
  const { model } = await searchParams;
  const modelId = isUuid(model) ? model : undefined;

  const [services, categories] = await Promise.all([loadServices(), loadCategories()]);
  if (services === null) {
    return (
      <div className="pt-10">
        <Notice tone="critical">We couldn&apos;t load this service. Refresh the page to try again.</Notice>
      </div>
    );
  }

  const summary = services.find((service) => service.slug === slug);
  if (!summary) notFound();

  // Only a successful model-specific call changes the price label, so a failed call never shows a wrong price.
  const forModel = modelId ? await loadService(summary.id, modelId) : null;
  const category = categories?.find((c) => c.id === summary.category_id);
  const price = forModel ? forModel.starting_price_paise : summary.starting_price_paise;
  const modelQuery = modelId ? `?model=${modelId}` : "";
  const inclusions = summary.inclusions ?? [];
  const faqs = summary.faqs ?? [];
  const photo = SERVICE_PHOTOS[slug];

  const facts: Array<[string, string]> = [
    ["Duration", `About ${summary.duration_minutes} min`],
    ["Doorstep", summary.doorstep_available ? "Available" : "Not available"],
    ["Workshop", summary.workshop_required ? "Visit needed" : "Not needed"],
    ["Warranty", summary.warranty_days ? `${summary.warranty_days} days` : "Being finalised"],
  ];

  return (
    <article className="flex flex-col gap-10 pt-8">
      <nav aria-label="Breadcrumb" className="type-body-s text-fg-secondary">
        <ol className="flex flex-wrap items-center gap-2">
          <li>
            <Link href={`/services${modelQuery}`} className="underline underline-offset-4 focus-visible:focus-ring">
              Services
            </Link>
          </li>
          {category ? (
            <li aria-hidden="true" className="text-fg-tertiary">
              / {category.name}
            </li>
          ) : null}
        </ol>
      </nav>

      <header className="flex flex-col gap-4">
        <h1 className="type-display-m">{summary.name}</h1>
        {summary.description ? (
          <p className="type-body-l max-w-measure text-fg-secondary">{summary.description}</p>
        ) : null}
        <div>
          <DraftPricingNotice />
        </div>
      </header>

      {photo ? (
        <figure className="flex flex-col gap-3 md:max-w-xl">
          <Image
            src={photo.src}
            alt={photo.alt}
            width={photo.width}
            height={photo.height}
            sizes="(min-width: 768px) 36rem, 100vw"
            className="h-auto w-full border border-line"
          />
          <figcaption className="type-caption text-fg-tertiary">Illustrative photo. Not a specific vehicle or technician.</figcaption>
        </figure>
      ) : null}

      <dl className="grid grid-cols-2 gap-px border border-line bg-line md:grid-cols-4">
        {facts.map(([label, value]) => (
          <div key={label} className="flex flex-col gap-1 bg-surface p-4">
            <dt className="type-label text-fg-tertiary">{label}</dt>
            <dd className="type-body font-semibold numeric">{value}</dd>
          </div>
        ))}
      </dl>

      <section aria-labelledby="price" className="flex flex-col gap-3 border border-line bg-surface p-5 md:max-w-xl">
        <h2 id="price" className="type-label text-fg-tertiary">
          {forModel ? "Price for your car" : "Starting price"}
        </h2>
        {price == null ? (
          <p className="type-title-m">
            {forModel ? "Not published for this model yet" : "Not published yet"}
          </p>
        ) : (
          <p className="type-readout-l numeric">{formatPaise(price)}</p>
        )}
        <p className="type-body-s text-fg-secondary">
          {forModel
            ? "The price for the model you selected. "
            : "To see the price for your car, choose your model on the services page. "}
          Final price and tax are confirmed at booking.
        </p>
        <div className="flex flex-wrap items-center gap-4 pt-2">
          <Link
            href={`/book?service=${summary.id}`}
            className="inline-flex h-control-l items-center rounded-xs border border-accent-edge bg-accent px-6 type-body font-semibold text-fg-on-accent transition-colors hover:bg-accent-hover focus-visible:focus-ring"
          >
            Book this service
          </Link>
          <Link
            href="/account/vehicles"
            className="type-body-s font-semibold underline underline-offset-4 focus-visible:focus-ring"
          >
            Save your car for later
          </Link>
        </div>
      </section>

      {inclusions.length > 0 ? (
        <section aria-labelledby="included" className="flex flex-col gap-4">
          <h2 id="included" className="type-title-l">
            What&apos;s included
          </h2>
          <ul className="flex flex-col gap-3">
            {inclusions.map((item) => (
              <li key={item} className="flex items-start gap-3 type-body">
                <span aria-hidden="true" className="mt-1 inline-block h-2 w-2 shrink-0 bg-accent" />
                {item}
              </li>
            ))}
          </ul>
        </section>
      ) : null}

      {faqs.length > 0 ? (
        <section aria-labelledby="faq" className="flex flex-col gap-4">
          <h2 id="faq" className="type-title-l">
            Questions
          </h2>
          <div className="border-t border-line">
            {faqs.map((faq) => (
              <details key={faq.q} className="group border-b border-line py-4">
                <summary className="flex cursor-pointer list-none items-center justify-between gap-4 type-title-s focus-visible:focus-ring">
                  {faq.q}
                  <span aria-hidden="true" className="type-readout-s text-fg-tertiary group-open:hidden">+</span>
                  <span aria-hidden="true" className="type-readout-s hidden text-fg-tertiary group-open:inline">−</span>
                </summary>
                <p className="type-body mt-3 max-w-measure text-fg-secondary">{faq.a}</p>
              </details>
            ))}
          </div>
        </section>
      ) : null}

      <div>
        <Link href="/services" className="type-body-s font-semibold underline underline-offset-4 focus-visible:focus-ring">
          Back to services
        </Link>
      </div>
    </article>
  );
}
