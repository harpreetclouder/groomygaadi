"use client";

import { useEffect, useState } from "react";
import { SelectField } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";

export interface MakeModelValue {
  makeId: string;
  modelId: string;
}

interface Option {
  id: string;
  name: string;
}

interface Props {
  value: MakeModelValue;
  onChange: (next: MakeModelValue) => void;
  disabled?: boolean;
}

const LOAD_ERROR = "Vehicle makes could not be loaded. Refresh the page to try again.";

/**
 * Two dependent native selects: make, then model. Changing the make clears the model, so a model
 * never belongs to the wrong make. Used by the catalogue car picker and the vehicle form.
 */
export function MakeModelSelect({ value, onChange, disabled = false }: Props) {
  const [makes, setMakes] = useState<Option[] | null>(null);
  const [makesError, setMakesError] = useState(false);
  // Keyed by make so a stale model list from a previous make is never shown.
  const [modelState, setModelState] = useState<{ makeId: string; items: Option[] | null } | null>(null);

  useEffect(() => {
    let active = true;
    browserApi
      .GET("/v1/public/vehicle-makes")
      .then(({ data }) => {
        if (!active) return;
        if (data) setMakes(data.items ?? []);
        else setMakesError(true);
      })
      .catch(() => {
        if (active) setMakesError(true);
      });
    return () => {
      active = false;
    };
  }, []);

  const { makeId } = value;
  useEffect(() => {
    if (!makeId) return;
    let active = true;
    browserApi
      .GET("/v1/public/vehicle-makes/{make_id}/models", { params: { path: { make_id: makeId } } })
      .then(({ data }) => {
        if (active) setModelState({ makeId, items: data ? (data.items ?? []) : null });
      })
      .catch(() => {
        if (active) setModelState({ makeId, items: null });
      });
    return () => {
      active = false;
    };
  }, [makeId]);

  const loaded = modelState?.makeId === makeId ? modelState : null;
  const models = loaded?.items ?? [];
  const modelsLoading = Boolean(makeId) && loaded === null;
  const modelsFailed = loaded !== null && loaded.items === null;

  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <SelectField
        label="Make"
        value={value.makeId}
        disabled={disabled || makes === null}
        onChange={(e) => onChange({ makeId: e.target.value, modelId: "" })}
      >
        <option value="">Choose a make</option>
        {(makes ?? []).map((make) => (
          <option key={make.id} value={make.id}>
            {make.name}
          </option>
        ))}
      </SelectField>
      <SelectField
        label="Model"
        value={value.modelId}
        disabled={disabled || !makeId || modelsLoading || modelsFailed}
        onChange={(e) => onChange({ makeId: value.makeId, modelId: e.target.value })}
      >
        <option value="">
          {!makeId ? "Choose a make first" : modelsLoading ? "Loading models…" : modelsFailed ? "Models unavailable" : "Choose a model"}
        </option>
        {models.map((model) => (
          <option key={model.id} value={model.id}>
            {model.name}
          </option>
        ))}
      </SelectField>
      {makesError ? (
        <p role="alert" className="type-body-s text-fg-critical sm:col-span-2">
          {LOAD_ERROR}
        </p>
      ) : null}
    </div>
  );
}
