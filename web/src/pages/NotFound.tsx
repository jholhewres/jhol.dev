import { Link } from "react-router-dom";
import { useLanguage } from "../context/LanguageContext";

export default function NotFound() {
  const { t } = useLanguage();

  return (
    <div className="py-20 text-center animate-fade-in">
      <h1 className="text-3xl font-bold text-[var(--color-fg)] mb-3">404</h1>
      <p className="text-[var(--color-fg-muted)] mb-6">{t("notfound.message")}</p>
      <Link to="/" className="text-accent hover:text-accent-hover transition-colors">
        ← {t("notfound.back")}
      </Link>
    </div>
  );
}
