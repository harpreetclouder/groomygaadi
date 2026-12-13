"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { Button, Notice, TextField, checkEmail, checkName, fieldErrors, focusFirstInvalid } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";
import { asProblem, describeProblem } from "@/lib/problem";

interface Props {
  initial: { fullName: string; email: string; phoneLabel: string };
}

export function ProfileForm({ initial }: Props) {
  const router = useRouter();
  const [fullName, setFullName] = useState(initial.fullName);
  const [email, setEmail] = useState(initial.email);
  const [errors, setErrors] = useState<{ fullName?: string; email?: string }>({});
  const [notice, setNotice] = useState<{ tone: "success" | "critical"; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setNotice(null);
    const next = fieldErrors({
      fullName: checkName(fullName, false),
      email: checkEmail(email, false),
    });
    setErrors(next);
    if (Object.keys(next).length > 0) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    setBusy(true);
    try {
      const { response, error } = await browserApi.PATCH("/v1/me/profile", {
        body: {
          full_name: fullName.trim() || null,
          email: email.trim() || null,
        },
      });
      if (response.ok) {
        setNotice({ tone: "success", text: "Profile saved." });
        router.refresh();
        return;
      }
      const problem = asProblem(error);
      const next: { fullName?: string; email?: string } = {};
      for (const fieldError of problem.errors ?? []) {
        if (fieldError.field === "full_name") next.fullName = fieldError.message;
        if (fieldError.field === "email") next.email = fieldError.message;
      }
      setErrors(next);
      if (Object.keys(next).length === 0) setNotice({ tone: "critical", text: describeProblem(problem) });
    } catch {
      setNotice({ tone: "critical", text: "We couldn't reach the server. Check your connection and try again." });
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={onSubmit} noValidate className="flex max-w-lg flex-col gap-6">
      <TextField
        label="Full name"
        autoComplete="name"
        maxLength={120}
        optional
        value={fullName}
        onChange={(e) => {
          setFullName(e.target.value);
          if (errors.fullName) setErrors((prev) => ({ ...prev, fullName: undefined }));
        }}
        check={(value) => checkName(value, false)}
        error={errors.fullName}
      />
      <TextField
        label="Email"
        type="email"
        autoComplete="email"
        optional
        inputMode="email"
        spellCheck={false}
        hint="Used for booking receipts once bookings open."
        value={email}
        onChange={(e) => {
          setEmail(e.target.value);
          if (errors.email) setErrors((prev) => ({ ...prev, email: undefined }));
        }}
        check={(value) => checkEmail(value, false)}
        error={errors.email}
      />
      <div className="flex flex-col gap-1">
        <p className="type-body-s font-semibold text-fg">Mobile number</p>
        <p className="numeric type-readout-m text-fg">{initial.phoneLabel}</p>
        <p className="type-caption text-fg-tertiary">Changing your number needs verification. That is not available yet.</p>
      </div>
      {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
      <div>
        <Button type="submit" size="l" loading={busy}>
          Save changes
        </Button>
      </div>
    </form>
  );
}
