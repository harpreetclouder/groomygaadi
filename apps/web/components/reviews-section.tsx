"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { Button, Notice, SelectField, TextAreaField, checkOptionalMax, fieldErrors, focusFirstInvalid } from "@groomygaadi/ui";

type PublicReview = {
  id: string;
  display_name: string;
  area: string;
  service: string;
  rating: number;
  comment?: string | null;
  created_at: string;
  verified_booking: boolean;
};

type Reviewable = { id: string; ref: string; stage: string };

export function ReviewsSection() {
  const [published, setPublished] = useState<PublicReview[] | null>(null);
  const [reviewable, setReviewable] = useState<Reviewable[]>([]);
  const [signedIn, setSignedIn] = useState(false);
  const [bookingId, setBookingId] = useState("");
  const [rating, setRating] = useState("5");
  const [comment, setComment] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [fields, setFields] = useState<{ booking?: string; rating?: string; comment?: string }>({});
  const [saved, setSaved] = useState(false);

  async function load() {
    const reviewsRes = await fetch("/api/v1/public/reviews", { cache: "no-store" });
    if (reviewsRes.ok) {
      const data = await reviewsRes.json();
      setPublished(data.items ?? []);
    } else {
      setPublished([]);
    }
    const mine = await fetch("/api/v1/me/reviewable-bookings", { cache: "no-store" });
    if (mine.status === 401) {
      setSignedIn(false);
      setReviewable([]);
      return;
    }
    if (mine.ok) {
      setSignedIn(true);
      const data = await mine.json();
      const items = (data.items ?? []) as Reviewable[];
      setReviewable(items);
      setBookingId(items[0]?.id ?? "");
    }
  }

  useEffect(() => {
    void load();
  }, []);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const next = fieldErrors({
      booking: bookingId ? undefined : "Choose a completed visit.",
      rating: /^[1-5]$/.test(rating) ? undefined : "Choose a rating from 1 to 5.",
      comment: checkOptionalMax(comment, 1000, "Keep the review within 1000 characters."),
    });
    setFields(next);
    if (Object.keys(next).length > 0) {
      focusFirstInvalid(e.currentTarget);
      return;
    }
    setBusy(true);
    setError(null);
    try {
      const res = await fetch(`/api/v1/me/bookings/${bookingId}/feedback`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ rating: Number(rating), comment: comment.trim() || undefined }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        setError(data.detail ?? "Could not save this review.");
        return;
      }
      setSaved(true);
      setComment("");
      await load();
    } catch {
      setError("Network error while saving the review.");
    } finally {
      setBusy(false);
    }
  }

  const count = published?.length ?? 0;

  return (
    <div className="flex flex-col gap-6">
      <p className="type-readout-m text-fg-accent">Published reviews: {count}</p>
      {published === null ? (
        <p className="type-body text-fg-secondary">Loading published reviews…</p>
      ) : count === 0 ? (
        <p className="type-body text-fg-secondary">
          We are new in South Bangalore, so there are no reviews to show yet. When they arrive, only reviews from
          completed, paid bookings appear here, unedited.
        </p>
      ) : (
        <ul className="flex flex-col gap-4">
          {published.map((item) => (
            <li key={item.id} className="rounded-s border border-line bg-surface p-4">
              <p className="type-title-s">
                {item.display_name} · {item.area}
              </p>
              <p className="type-body-s text-fg-secondary">
                {item.service} · {new Date(item.created_at).toLocaleDateString("en-IN")} · {item.rating}/5
              </p>
              {item.comment ? <p className="type-body mt-2">{item.comment}</p> : null}
              {item.verified_booking ? <p className="type-readout-s mt-2 text-fg-accent">Verified booking</p> : null}
            </li>
          ))}
        </ul>
      )}

      <div className="rounded-s border border-line bg-surface p-5">
        <p className="type-title-s">Give a review</p>
        <p className="type-body-s mt-2 text-fg-secondary">
          Reviews open after a completed, paid visit. The published text stays unedited.
        </p>
        {!signedIn ? (
          <p className="type-body-s mt-4">
            <Link href="/login?next=/%23reviews" className="font-semibold text-fg-accent underline underline-offset-4">
              Sign in
            </Link>{" "}
            to review a completed paid visit.
          </p>
        ) : reviewable.length === 0 ? (
          <p className="type-body-s mt-4 text-fg-secondary">No completed paid visit is waiting for a review.</p>
        ) : saved ? (
          <Notice tone="success">Review saved. It appears above as written.</Notice>
        ) : (
          <form onSubmit={onSubmit} noValidate className="mt-4 flex flex-col gap-4">
            {error ? <Notice tone="critical">{error}</Notice> : null}
            <SelectField
              label="Booking"
              value={bookingId}
              onChange={(e) => {
                setBookingId(e.target.value);
                setFields((prev) => (prev.booking ? { ...prev, booking: undefined } : prev));
              }}
              check={(value) => (value ? undefined : "Choose a completed visit.")}
              error={fields.booking}
            >
              {reviewable.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.ref}
                </option>
              ))}
            </SelectField>
            <SelectField
              label="Rating"
              value={rating}
              onChange={(e) => {
                setRating(e.target.value);
                setFields((prev) => (prev.rating ? { ...prev, rating: undefined } : prev));
              }}
              check={(value) => (/^[1-5]$/.test(value) ? undefined : "Choose a rating from 1 to 5.")}
              error={fields.rating}
            >
              {[5, 4, 3, 2, 1].map((n) => (
                <option key={n} value={String(n)}>
                  {n}
                </option>
              ))}
            </SelectField>
            <TextAreaField
              label="Review"
              value={comment}
              onChange={(e) => {
                setComment(e.target.value);
                setFields((prev) => (prev.comment ? { ...prev, comment: undefined } : prev));
              }}
              check={(value) => checkOptionalMax(value, 1000, "Keep the review within 1000 characters.")}
              error={fields.comment}
              optional
              maxLength={1000}
              rows={3}
            />
            <Button type="submit" disabled={busy}>
              {busy ? "Saving…" : "Submit review"}
            </Button>
          </form>
        )}
      </div>
    </div>
  );
}
