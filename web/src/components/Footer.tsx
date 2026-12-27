import { useLanguage } from "../context/LanguageContext";
import SocialLinks from "./SocialLinks";

export default function Footer() {
  const { t } = useLanguage();

  return (
    <footer className="border-t border-[var(--color-border)] mt-20">
      <div className="mx-auto max-w-[720px] px-5 py-8 flex flex-col sm:flex-row items-center justify-between gap-4 text-sm text-[var(--color-fg-subtle)]">
        <SocialLinks />
        <span>
          &copy; {new Date().getFullYear()} Jhol Hewres. {t("footer.built_with")}
        </span>
      </div>
    </footer>
  );
}
