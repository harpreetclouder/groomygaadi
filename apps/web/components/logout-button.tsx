"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, Notice } from "@groomygaadi/ui";
import { browserApi } from "@/lib/api";

export function LogoutButton() {
  const router = useRouter();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function signOut() {
    setBusy(true);
    setError(null);
    try {
      const { response } = await browserApi.POST("/v1/auth/logout");
      // 401 means the session already ended, so the visitor is signed out either way.
      if (response.ok || response.status === 401) {
        router.replace("/");
        router.refresh();
      } else {
        setError("We couldn't sign you out. Try again.");
      }
    } catch {
      setError("We couldn't reach the server. Try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <Button variant="secondary" size="m" loading={busy} onClick={() => void signOut()}>
        Sign out
      </Button>
      {error ? <Notice tone="critical">{error}</Notice> : null}
    </div>
  );
}
