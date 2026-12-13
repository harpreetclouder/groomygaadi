"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { MechanicAuth } from "./mechanic-auth";

const API_BASE = process.env.NEXT_PUBLIC_API_BASE_URL ?? "/api";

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
  const date = s.toLocaleDateString("en-IN", { day: "numeric", month: "short", timeZone: "Asia/Kolkata" });
  const t1 = s.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Kolkata" });
  const t2 = e.toLocaleTimeString("en-IN", { hour: "2-digit", minute: "2-digit", timeZone: "Asia/Kolkata" });
  return `${date} · ${t1}–${t2}`;
}

const BLOCKED_STATUSES = new Set(["RESERVED", "PENDING_ACCEPTANCE", "ACCEPTED"]);

export function MechanicConsole() {
  const [profile, setProfile] = useState<MechanicProfile | null>(null);
  const [jobs, setJobs] = useState<MechanicJob[]>([]);
  const [loading, setLoading] = useState(true);
  const [authRequired, setAuthRequired] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [sharingJobId, setSharingJobId] = useState<string | null>(null);
  const [liveStatus, setLiveStatus] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const watchIdRef = useRef<number | null>(null);
  const lastSentRef = useRef<number>(0);

  const stopSharing = useCallback(() => {
    if (watchIdRef.current !== null && typeof navigator !== "undefined" && navigator.geolocation) {
      navigator.geolocation.clearWatch(watchIdRef.current);
      watchIdRef.current = null;
    }
    setSharingJobId(null);
    setLiveStatus(null);
  }, []);

  useEffect(() => () => stopSharing(), [stopSharing]);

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
      if (!meRes.ok) throw new Error(`Profile load failed (${meRes.status})`);
      if (!jobsRes.ok) throw new Error(`Jobs load failed (${jobsRes.status})`);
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
      if (!res.ok) throw new Error(`Could not update availability (${res.status})`);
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
      if (!res.ok) throw new Error(body?.detail ?? `Could not ${action} job (${res.status})`);
      setNotice(action === "accept" ? "Job accepted. Tap Check In when departing to share live location." : "Job declined.");
      await loadAll();
    } catch (e) {
      setError(e instanceof Error ? e.message : `Failed to ${action} job.`);
    } finally {
      setBusyId(null);
    }
  }

  async function sendLocationPing(assignmentId: string, coords: { lat: number; lng: number; accuracy_m?: number; speed_mps?: number }) {
    const res = await fetch(`${API_BASE}/v1/mechanic/jobs/${assignmentId}/location`, {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(coords),
    });
    if (res.ok) {
      const data = (await res.json()) as { distance_m: number; eta_minutes: number };
      setLiveStatus(`Live sharing ON · ${data.distance_m}m away · ETA ~${data.eta_minutes} min`);
    }
  }

  async function completeJob(assignmentId: string) {
    setBusyId(assignmentId);
    setError(null);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/v1/mechanic/jobs/${assignmentId}/complete`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({}),
      });
      const body = (await res.json().catch(() => null)) as { detail?: string } | null;
      if (!res.ok) throw new Error(body?.detail ?? `Could not complete visit (${res.status})`);
      stopSharing();
      setNotice("Visit marked complete.");
      await loadAll();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to complete visit.");
    } finally {
      setBusyId(null);
    }
  }

  async function checkInAndShare(assignmentId: string, simulated?: { lat: number; lng: number }) {
    setBusyId(assignmentId);
    setError(null);
    setNotice(null);

    const doCheckIn = async (coords?: { lat: number; lng: number; accuracy_m?: number }) => {
      try {
        const res = await fetch(`${API_BASE}/v1/mechanic/jobs/${assignmentId}/checkin`, {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(coords ?? {}),
        });
        const body = (await res.json().catch(() => null)) as { detail?: string; distance_m?: number; eta_minutes?: number } | null;
        if (!res.ok) throw new Error(body?.detail ?? `Check-in failed (${res.status})`);

        setSharingJobId(assignmentId);
        setNotice("Checked in! Customer notified and live location is now visible on their dashboard.");
        if (body?.distance_m !== undefined && body?.eta_minutes !== undefined) {
          setLiveStatus(`Live sharing ON · ${body.distance_m}m away · ETA ~${body.eta_minutes} min`);
        } else {
          setLiveStatus("Live sharing ON · Waiting for GPS fix…");
        }

        if (!simulated && typeof navigator !== "undefined" && navigator.geolocation) {
          stopSharing();
          setSharingJobId(assignmentId);
          watchIdRef.current = navigator.geolocation.watchPosition(
            (pos) => {
              const now = Date.now();
              if (now - lastSentRef.current < 4000) return;
              lastSentRef.current = now;
              void sendLocationPing(assignmentId, {
                lat: pos.coords.latitude,
                lng: pos.coords.longitude,
                accuracy_m: pos.coords.accuracy,
                speed_mps: pos.coords.speed ?? undefined,
              });
            },
            () => setError("GPS watch interrupted — tap Check In again or use Simulated GPS."),
            { enableHighAccuracy: true, maximumAge: 5000, timeout: 10000 }
          );
        }
        await loadAll();
      } catch (e) {
        setError(e instanceof Error ? e.message : "Failed to check in.");
      } finally {
        setBusyId(null);
      }
    };

    if (simulated) {
      await doCheckIn(simulated);
      return;
    }

    if (typeof navigator !== "undefined" && navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (pos) => void doCheckIn({ lat: pos.coords.latitude, lng: pos.coords.longitude, accuracy_m: pos.coords.accuracy }),
        () => void doCheckIn(undefined),
        { enableHighAccuracy: true, timeout: 6000 }
      );
    } else {
      await doCheckIn(undefined);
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
          <p className="type-label text-fg-accent">Field Status · Live Tracking Ready</p>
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

        {liveStatus && (
          <p role="status" className="mt-3 rounded-sm border-2 border-accent-edge bg-accent px-3 py-2 font-mono type-body-s font-semibold text-fg-on-accent">
            {liveStatus}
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
          <MechanicAuth onSignedIn={() => void loadAll()} />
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

      <section id="blocked-windows" aria-label="Blocked arrival windows" className="flex flex-col gap-3">
        <h2 className="type-title-m font-semibold text-fg">Blocked windows</h2>
        <p className="type-body-s text-fg-secondary">
          Confirmed customer slots assigned to you. These times stay blocked on the customer calendar.
        </p>
        {jobs.filter((job) => BLOCKED_STATUSES.has(job.status)).length === 0 ? (
          <div className="rounded-md border-2 border-line-strong bg-surface p-5">
            <p className="type-body text-fg-secondary">No blocked windows on your calendar yet.</p>
          </div>
        ) : (
          <ul className="flex flex-col gap-2">
            {jobs
              .filter((job) => BLOCKED_STATUSES.has(job.status))
              .map((job) => (
                <li
                  key={`blocked-${job.id}`}
                  className="rounded-md border-2 border-line-strong bg-surface px-4 py-3"
                >
                  <p className="font-mono type-body-s font-semibold text-fg">{job.booking_ref}</p>
                  <p className="font-mono type-body-s text-fg-secondary">
                    {formatSlot(job.reserved_from, job.reserved_to)} IST · {job.status}
                  </p>
                </li>
              ))}
          </ul>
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
            {job.status === "ACCEPTED" && (
              <div className="mt-2 flex flex-col gap-3 sm:flex-row">
                {sharingJobId === job.id ? (
                  <button
                    type="button"
                    onClick={() => stopSharing()}
                    className="inline-flex min-h-[52px] flex-1 items-center justify-center rounded-sm border-2 border-danger bg-canvas px-4 py-3 type-label font-semibold text-danger"
                  >
                    Stop Live Location Sharing
                  </button>
                ) : (
                  <button
                    type="button"
                    disabled={busyId === job.id}
                    onClick={() => void checkInAndShare(job.id)}
                    className="inline-flex min-h-[52px] flex-1 items-center justify-center rounded-sm border-2 border-line-strong bg-accent px-4 py-3 type-label font-semibold text-fg-on-accent"
                  >
                    {busyId === job.id ? "Checking in..." : "Check In & Share Live Location"}
                  </button>
                )}
                <button
                  type="button"
                  disabled={busyId === job.id}
                  onClick={() => void checkInAndShare(job.id, { lat: 12.9279, lng: 77.6271 })}
                  className="inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-4 py-3 type-label font-semibold text-fg"
                >
                  Simulate BLR GPS
                </button>
                <button
                  type="button"
                  disabled={busyId === job.id}
                  onClick={() => void completeJob(job.id)}
                  className="inline-flex min-h-[52px] items-center justify-center rounded-sm border-2 border-line-strong bg-canvas px-4 py-3 type-label font-semibold text-fg"
                >
                  {busyId === job.id ? "Completing..." : "Complete visit"}
                </button>
              </div>
            )}
          </article>
        ))}
      </section>
    </div>
  );
}
