import type { Metadata } from "next";
import { Notice } from "@groomygaadi/ui";
import { LoginForm } from "@/components/login-form";
import { safeNextPath } from "@/lib/phone";

export const metadata: Metadata = {
  title: "Sign in",
};

const oauthErrors: Record<string, string> = {
  oauth_unavailable: "Google and Apple sign-in are not available right now. Use your mobile number.",
  oauth_denied: "Sign-in was cancelled. You can try again, or use your mobile number.",
  oauth_failed: "We couldn't complete Google or Apple sign-in. Try again, or use your mobile number.",
};

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string; error?: string; link?: string }>;
}) {
  const { next, error, link } = await searchParams;
  const linking = link === "phone";
  const banner = error ? oauthErrors[error] : undefined;

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6 pt-12">
      <header className="flex flex-col gap-3">
        <h1 className="type-display-s">Sign in</h1>
        <p className="type-body text-fg-secondary">
          {linking
            ? "We confirmed your Google or Apple account. Add your mobile number to finish."
            : "Continue with Google or Apple, or use your mobile number. New here? The same steps create your account."}
        </p>
      </header>
      {banner ? <Notice tone="critical">{banner}</Notice> : null}
      <LoginForm next={safeNextPath(next, "/account")} />
    </div>
  );
}
