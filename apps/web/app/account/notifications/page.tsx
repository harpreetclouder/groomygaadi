import { NotificationsPanel } from "../../../components/notifications-panel";

export default function AccountNotificationsPage() {
  return (
    <div className="flex flex-col gap-4">
      <div>
        <h1 className="font-display type-title-l text-fg">Notifications &amp; Consents</h1>
        <p className="mt-1 type-body-s text-fg-secondary">
          Booking updates and your DPDP communication preferences.
        </p>
      </div>
      <NotificationsPanel />
    </div>
  );
}
