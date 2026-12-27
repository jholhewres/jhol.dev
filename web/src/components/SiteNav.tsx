import { Link, NavLink } from "react-router-dom";
import { useLanguage } from "../context/LanguageContext";
import ThemeToggle from "./ThemeToggle";

const PAGES = ["about", "blog", "projects", "experience", "contact"];

export default function SiteNav() {
  const { lang, setLang, t } = useLanguage();

  return (
    <header className="flex flex-wrap items-center gap-x-5 gap-y-3 text-sm">
      <Link to="/" className="font-semibold text-[var(--color-fg)] hover:text-accent transition-colors">
        jhol.dev
      </Link>
      <nav
        aria-label={t("nav.label")}
        className="order-last w-full sm:order-none sm:w-auto flex flex-wrap gap-x-4 gap-y-1"
      >
        {PAGES.map((page) => (
          <NavLink
            key={page}
            to={`/${page}`}
            className={({ isActive }) =>
              `py-1 border-b-2 transition-colors ${
                isActive
                  ? "border-accent text-[var(--color-fg)] font-medium"
                  : "border-transparent text-[var(--color-fg-muted)] hover:text-accent"
              }`
            }
          >
            {t(`nav.${page}`)}
          </NavLink>
        ))}
      </nav>
      <div className="ml-auto flex items-center gap-2">
        <button
          onClick={() => setLang(lang === "en" ? "pt" : "en")}
          aria-label={t("nav.switch_language")}
          title={t("nav.switch_language")}
          className="h-7 px-2 text-xs rounded border border-[var(--color-border)] text-[var(--color-fg-subtle)] hover:text-[var(--color-fg)] hover:border-[var(--color-fg-subtle)] transition-colors"
        >
          {lang === "en" ? "br" : "en"}
        </button>
        <ThemeToggle />
      </div>
    </header>
  );
}
