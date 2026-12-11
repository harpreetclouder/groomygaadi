import Link from "next/link";
import type { ReactNode } from "react";
import { LogoutButton } from "@/components/logout-button";
import { requireCustomer } from "@/lib/session";

const links = [
  { href: "/account", label: "Profile" },
  { href: "/account/bookings", label: "Bookings" },
  { href: "/account/notifications", label: "Notifications" },
  { href: "/account/vehicles", label: "Vehicles" },
  { href: "/account/addresses", label: "Addresses" },
];

/** Every account page sits behind this guard. A signed-out visitor goes to sign-in and returns here afterwards. */
export default async function AccountLayout({ children }: { children: ReactNode }) {
  await requireCustomer("/account");

  return (
    <div className="grid gap-10 pt-10 md:grid-cols-[13rem_1fr]">
      <nav aria-label="Account" className="flex flex-col gap-4 md:sticky md:top-24 md:self-start">
        <ul className="flex flex-wrap gap-x-5 gap-y-2 md:flex-col md:gap-1">
          {links.map((link) => (
            <li key={link.href}>
              <Link
                href={link.href}
                className="type-body font-semibold text-fg-secondary hover:text-fg hover:underline underline-offset-4 focus-visible:focus-ring"
              >
                {link.label}
              </Link>
            </li>
          ))}
        </ul>
        <div className="md:pt-4">
          <LogoutButton />
        </div>
      </nav>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
