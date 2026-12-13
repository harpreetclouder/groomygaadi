import { site } from "@/lib/site";

export function SiteFooter() {
  return (
    <footer className="mt-section border-t border-line">
      <div className="mx-auto grid w-full max-w-[88rem] gap-4 px-margin py-10 md:grid-cols-2">
        <p className="type-body-s text-fg-secondary">
          © {new Date().getFullYear()} {site.name}. Serving {site.area}.
        </p>
        <p className="type-body-s text-fg-tertiary md:text-right">
          Privacy, terms and warranty wording are pending legal review and will be published before launch.
        </p>
      </div>
    </footer>
  );
}
