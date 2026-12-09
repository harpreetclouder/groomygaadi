"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@groomygaadi/ui";
import { servicesHref } from "@/lib/catalogue";
import { MakeModelSelect, type MakeModelValue } from "./make-model-select";

interface Props {
  makeId?: string;
  modelId?: string;
  categoryId?: string;
}

/**
 * Picks the car that drives the displayed price. The choice lives in the URL (?make&model), not in the account,
 * so it is shareable and nothing is saved.
 */
export function CatalogueVehiclePicker({ makeId, modelId, categoryId }: Props) {
  const router = useRouter();
  const [value, setValue] = useState<MakeModelValue>({ makeId: makeId ?? "", modelId: modelId ?? "" });

  function apply(next: MakeModelValue) {
    setValue(next);
    router.replace(
      servicesHref({ category: categoryId, make: next.makeId || undefined, model: next.modelId || undefined }),
      { scroll: false },
    );
  }

  return (
    <section aria-labelledby="your-car" className="flex flex-col gap-4 border border-line bg-surface p-5">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <h2 id="your-car" className="type-title-s">
          Your car
        </h2>
        {value.modelId ? (
          <Button variant="ghost" size="s" onClick={() => apply({ makeId: "", modelId: "" })}>
            Clear car
          </Button>
        ) : null}
      </div>
      <p className="type-body-s text-fg-secondary">
        Choose your model, then open a service to see its price for your car. Nothing is saved to your account.
      </p>
      <MakeModelSelect value={value} onChange={apply} />
    </section>
  );
}
