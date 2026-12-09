import type { Metadata } from "next";
import { LoginForm } from "@/components/login-form";
import { safeNextPath } from "@/lib/phone";

export const metadata: Metadata = {
  title: "Sign in",
};

export default async function LoginPage({ searchParams }: { searchParams: Promise<{ next?: string }> }) {
  const { next } = await searchParams;

  return (
    <div className="mx-auto flex w-full max-w-md flex-col gap-6 pt-12">
      <header className="flex flex-col gap-3">
        <h1 className="type-display-s">Sign in</h1>
        <p className="type-body text-fg-secondary">
          Use your mobile number. New here? The same steps create your account.
        </p>
      </header>
      <LoginForm next={safeNextPath(next, "/account")} />
    </div>
  );
}
