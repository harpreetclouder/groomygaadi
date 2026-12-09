import type { Metadata } from "next";
import Link from "next/link";
import { Notice } from "@groomygaadi/ui";
import { CatalogueVehiclePicker } from "@/components/catalogue-vehicle-picker";
import { DraftPricingNotice } from "@/components/draft-pricing-notice";
import { isUuid, loadCategories, loadServices, servicesHref, startingPriceLabel } from "@/lib/catalogue";

export const metadata: Metadata = {
  title: "Services",
  description: "Doorstep and workshop car services in South Bangalore, with starting prices.",
};

type SearchParams = Promise<{ category?: string; make?: string; model?: string }>;

function chipClass(active: boolean): string {
  return [
    "inline-flex h-control-s items-center border px-3 type-body-s font-semibold focus-visible:focus-ring",
    active ? "border-line-emphasis bg-surface-sunken text-fg" : "border-line-strong text-fg-secondary hover:text-fg",
  ].join(" ");
}

export default async function ServicesPage({ searchParams }: { searchParams: SearchParams }) {
  const sp = await searchParams;
  const categoryId = isUuid(sp.category) ? sp.category : undefined;
  const makeId = isUuid(sp.make) ? sp.make : undefined;
  const modelId = isUuid(sp.model) ? sp.model : undefined;

  const [categories, services] = await Promise.all([loadCategories(), loadServices(categoryId)]);
  const modelQuery = modelId ? `?model=${modelId}` : "";

  return (
    <div className="flex flex-col gap-8 pt-10">
      <header className="flex flex-col gap-4">
        <h1 className="type-display-m">Services</h1>
        <p className="type-body-l max-w-measure text-fg-secondary">
          Starting prices are shown below. Open a service with your car selected to see its price for your model.
        </p>
        <div>
          <DraftPricingNotice />
        </div>
      </header>

      <CatalogueVehiclePicker makeId={makeId} modelId={modelId} categoryId={categoryId} />

      <nav aria-label="Filter by category" className="flex flex-wrap gap-2">
        <Link
          href={servicesHref({ make: makeId, model: modelId })}
          aria-current={categoryId ? undefined : "page"}
          className={chipClass(!categoryId)}
        >
          All
        </Link>
        {(categories ?? []).map((category) => (
          <Link
            key={category.id}
            href={servicesHref({ category: category.id, make: makeId, model: modelId })}
            aria-current={categoryId === category.id ? "page" : undefined}
            className={chipClass(categoryId === category.id)}
          >
            {category.name}
          </Link>
        ))}
      </nav>

      {services === null ? (
        <Notice tone="critical">We couldn&apos;t load services. Refresh the page to try again.</Notice>
      ) : services.length === 0 ? (
        <Notice>No services are published in this category yet.</Notice>
      ) : (
        <ul className="border-t border-line">
          {services.map((service) => (
            <li
              key={service.id}
              className="grid gap-3 border-b border-line py-5 md:grid-cols-[1fr_auto] md:items-center md:gap-8"
            >
              <div className="flex flex-col gap-1.5">
                <h2 className="type-title-m">
                  <Link
                    href={`/services/${service.slug}${modelQuery}`}
                    className="underline-offset-4 hover:underline focus-visible:focus-ring"
                  >
                    {service.name}
                  </Link>
                </h2>
                {service.description ? <p className="type-body-s text-fg-secondary">{service.description}</p> : null}
                <p className="type-caption flex flex-wrap gap-x-4 text-fg-tertiary numeric">
                  <span>About {service.duration_minutes} min</span>
                  {service.doorstep_available ? <span>Doorstep available</span> : null}
                  {service.workshop_required ? <span>Workshop visit needed</span> : null}
                </p>
              </div>
              <p className="type-title-s numeric md:text-right">{startingPriceLabel(service.starting_price_paise)}</p>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
