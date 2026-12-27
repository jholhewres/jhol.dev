import { Link } from "react-router-dom";
import { useLanguage } from "../context/LanguageContext";
import SiteNav from "../components/SiteNav";

export default function NotFound() {
  const { t } = useLanguage();

  return (
    <div>
      <SiteNav />
      <div className="py-24 text-center animate-fade-in">
        <h1 className="text-6xl font-bold tracking-tight text-[var(--color-fg)] mb-3">404</h1>
        <p className="text-[var(--color-fg-muted)] mb-6">{t("notfound.message")}</p>
        <Link to="/" className="text-accent hover:text-accent-hover transition-colors">
          &larr; {t("notfound.back")}
        </Link>
      </div>
    </div>
  );
}
