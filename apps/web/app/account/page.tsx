import type { Metadata } from "next";
import { ProfileForm } from "@/components/profile-form";
import { requireCustomer } from "@/lib/session";
import { displayPhone } from "@/lib/phone";

export const metadata: Metadata = {
  title: "Profile",
};

export default async function ProfilePage() {
  const profile = await requireCustomer("/account");

  return (
    <div className="flex flex-col gap-8">
      <header>
        <h1 className="type-display-s">Profile</h1>
      </header>
      <ProfileForm
        initial={{
          fullName: profile.full_name ?? "",
          email: profile.email ?? "",
          phoneLabel: displayPhone(profile.phone_e164),
        }}
      />
    </div>
  );
}
