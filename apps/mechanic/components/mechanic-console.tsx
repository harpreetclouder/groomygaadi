"use client";

import { useCallback, useEffect, useState } from "react";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8080";

interface MechanicProfile {
  id: string;
  employee_code?: string;
  verification_status: string;
  availability: "OFFLINE" | "AVAILABLE" | "ON_JOB" | "ON_BREAK";
}

interface MechanicJob {
  id: string;
  booking_id: string;
  booking_ref: string;
  status: string;
  reserved_from: string;
  reserved_to: string;
  respond_by?: string;
}

const AVAILABILITY_OPTIONS = ["AVAILABLE", "ON_BREAK", "OFFLINE"] as const;

function formatSlot(start: string, end: string) {
  const s = new Date(start);
  const e = new Date(end);
  const date = s.toLocaleDateString("en-IN", { day: "numeric", month: "short" });
  const t1 = s.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" });
  const t2 = e.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit" });
  return `${date} · ${t1}–${t2}`;
}

export function MechanicConsole() {
  const [profile, setProfile] = useState<MechanicProfile | null>(null);
  const [jobs, setJobs] = useState<MechanicJob[]>([]);
  const [loading, setLoading] = useState(true);
  const [authRequired, setAuthRequired] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  const loadAll = useCallback(async () => {
    setLoading(true);
    setError(null);
    setAuthRequired(false);
    try {
      const [meRes, jobsRes] = await Promise.all([
        fetch(`${API_BASE}/v1/mechanic/me`, { credentials: "include" }),
        fetch(`${API_BASE}/v1/mechanic/jobs`, { credentials: "include" }),
      ]);
      if (meRes.status === 401 || meRes.status === 403 || jobsRes.status === 401 || jobsRes.status === 403) {
        setAuthRequired(true);
        setProfile(null);
        setJobs([]);
        return;
      }
      if (!meRes.ok) {
        throw new Error(`Profile load failed (${meRes.status})`);
      }
      if (!jobsRes.ok) {
        throw new Error(`Jobs load failed (${jobsRes.status})`);
      }
      const meData = (await meRes.json()) as MechanicProfile;
      const jobsData = (await jobsRes.json()) as { items?: MechanicJob[] };
      setProfile(meData);
      setJobs(jobsData.items ?? []);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load mechanic workspace.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadAll();
  }, [loadAll]);

  async function setAvailability(next: (typeof AVAILABILITY_OPTIONS)[number]) {
    setBusyId("avail");
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/mechanic/me/availability`, {
        method: "PUT",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ availability: next }),
      });
      if (!res.ok) {
        throw new Error(`Could not update availability (${res.status})`);
      }
      const updated = (await res.json()) as MechanicProfile;
      setProfile(updated);
      setNotice(`Shift status set to ${updated.availability}.`);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to update availability.");
    } finally {
      setBusyId(null);
    }
  }

  async function respondJob(assignmentId: string, action: "accept" | "reject") {
    setBusyId(assignmentId);
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/mechanic/jobs/${assignmentId}/${action}`, {
        method: "POST",
        credentials: "include",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": crypto.randomUUID(),
        },
        body: action === "reject" ? JSON.stringify({ reason: "Unavailable for slot" }) : undefined,
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) {
        throw new Error(body?.detail ?? `Could not ${action} job (${res.status})`);
      }
      setNotice(action === "accept" ? "Job accepted." : "Job declined.");
      await loadAll();
    } catch (e) {
      setError(e instanceof Error ? e.message : `Failed to ${action} job.`);
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <section
        id="profile"
        aria-labelledby="mechanic-status-heading"
        className="rounded-md border-2 border-line-strong bg-surface p-5"
      >
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="type-label text-fg-accent">Field Status · Sprint 3 Live</p>
          <button
            type="button"
            onClick={() => void loadAll()}
            disabled={loading}
            className="inline-flex min-h-[48px] items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-4 py-2 type-label font-semibold text-fg"
          >
            {loading ? "Refreshing..." : "Refresh"}
          </button>
        </div>

        <h1 id="mechanic-status-heading" className="mt-2 font-display type-title-l text-fg">
          {profile ? `Shift: ${profile.availability}` : "Mechanic Field Console"}
        </h1>

        {profile && (
          <p className="mt-1 font-mono type-body-s text-fg-secondary">
            {profile.employee_code ? `${profile.employee_code} · ` : ""}
            Verification: {profile.verification_status}
          </p>
        )}

        {notice && (
          <p role="status" className="mt-3 rounded-sm border-2 border-line-strong bg-canvas px-3 py-2 type-body-s font-semibold text-fg">
            {notice}
          </p>
        )}
        {error && (
          <p role="alert" className="mt-3 rounded-sm border-2 border-danger bg-canvas px-3 py-2 type-body-s font-semibold text-danger">
            {error}
          </p>
        )}

        {authRequired ? (
          <div className="mt-4 rounded-sm border-2 border-line-strong bg-canvas p-4">
            <p className="type-body font-semibold text-fg">Mechanic sign-in required</p>
            <p className="mt-1 type-body-s text-fg-secondary">
              Authenticate with a <code className="font-mono">MECHANIC</code> session against{" "}
              <code className="font-mono">{API_BASE}/v1/auth/otp/verify</code> to manage your shift and assigned jobs.
            </p>
          </div>
        ) : (
          <div className="mt-5 grid grid-cols-1 gap-3 sm:grid-cols-3">
            {AVAILABILITY_OPTIONS.map((opt) => {
              const active = profile?.availability === opt;
              return (
                <button
                  key={opt}
                  type="button"
                  disabled={busyId === "avail" || loading}
                  onClick={() => void setAvailability(opt)}
                  className={
                    active
                      ? "inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-4 py-3 type-label font-semibold text-fg-on-accent"
                      : "inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-4 py-3 type-label font-semibold text-fg"
                  }
                >
                  {opt.replace("_", " ")}
                </button>
              );
            })}
          </div>
        )}
      </section>

      <section id="jobs" aria-label="Assigned jobs" className="flex flex-col gap-4">
        <div className="flex items-center justify-between">
          <h2 className="type-title-m font-semibold text-fg">Assigned Jobs</h2>
          <span className="rounded-xs border-2 border-line-strong bg-surface px-2.5 py-1 font-mono type-label text-fg">
            {jobs.length}
          </span>
        </div>

        {!authRequired && !loading && jobs.length === 0 && (
          <div className="rounded-md border-2 border-line-strong bg-surface p-5">
            <p className="type-body text-fg-secondary">No jobs assigned to you right now.</p>
          </div>
        )}

        {jobs.map((job) => (
          <article
            key={job.id}
            className="flex flex-col gap-3 rounded-md border-2 border-line-strong bg-surface p-5"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono type-title-s font-semibold text-fg">{job.booking_ref}</span>
              <span className="rounded-xs border-2 border-line-strong bg-canvas px-2.5 py-1 type-label font-semibold text-fg">
                {job.status}
              </span>
            </div>
            <p className="font-mono type-body-s text-fg-secondary">
              Slot: {formatSlot(job.reserved_from, job.reserved_to)}
            </p>
            {job.status === "PENDING_ACCEPTANCE" && (
              <div className="mt-2 grid grid-cols-1 gap-3 sm:grid-cols-2">
                <button
                  type="button"
                  disabled={busyId === job.id}
                  onClick={() => void respondJob(job.id, "accept")}
                  className="inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-4 py-3 type-label font-semibold text-fg-on-accent"
                >
                  {busyId === job.id ? "Working..." : "Accept Job"}
                </button>
                <button
                  type="button"
                  disabled={busyId === job.id}
                  onClick={() => void respondJob(job.id, "reject")}
                  className="inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-4 py-3 type-label font-semibold text-fg"
                >
                  Decline Job
                </button>
              </div>
            )}
          </article>
        ))}
      </section>
    </div>
  );
}
