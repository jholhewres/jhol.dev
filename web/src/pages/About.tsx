import { useEffect, useState } from "react";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PageHeader from "../components/PageHeader";
import { ContentSkeleton } from "../components/Skeleton";

export default function About() {
  const { lang, t } = useLanguage();
  const [html, setHtml] = useState("");
  const [loading, setLoading] = useState(true);
  useSEO({ title: t("nav.about"), description: t("seo.about"), url: "/about" });

  useEffect(() => {
    setLoading(true);
    fetch(`/api/about?lang=${lang}`)
      .then((r) => r.json())
      .then((data) => setHtml(data.html ?? ""))
      .catch(() => setHtml(""))
      .finally(() => setLoading(false));
  }, [lang]);

  return (
    <div>
      <PageHeader title={t("nav.about")} />
      {loading ? (
        <ContentSkeleton />
      ) : (
        <div className="prose prose-about animate-fade-in" dangerouslySetInnerHTML={{ __html: html }} />
      )}
    </div>
  );
}
