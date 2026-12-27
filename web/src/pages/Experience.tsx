import { useEffect, useState } from "react";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PageHeader from "../components/PageHeader";
import Tags from "../components/Tags";
import { ExperienceListSkeleton } from "../components/Skeleton";

interface ExperienceItem {
  role: string;
  company: string;
  period: string;
  description: string;
  tags: string[];
}

const isCurrent = (period: string) => /(Present|Presente)$/.test(period);

export default function Experience() {
  const { lang, t } = useLanguage();
  const [items, setItems] = useState<ExperienceItem[]>([]);
  const [loading, setLoading] = useState(true);
  useSEO({ title: t("nav.experience"), description: t("seo.experience"), url: "/experience" });

  useEffect(() => {
    setLoading(true);
    fetch(`/api/experience?lang=${lang}`)
      .then((r) => r.json())
      .then((data) => setItems(data ?? []))
      .catch(() => setItems([]))
      .finally(() => setLoading(false));
  }, [lang]);

  return (
    <div>
      <PageHeader title={t("experience.title")} />

      {loading ? (
        <ExperienceListSkeleton count={3} />
      ) : items.length > 0 ? (
        <div className="relative animate-fade-in">
          {/* Timeline line */}
          <div className="absolute left-[7px] top-2 bottom-2 w-px bg-[var(--color-border)]" />

          <div className="space-y-10">
            {items.map((item, i) => (
              <div key={i} className="relative pl-8">
                {/* Timeline dot */}
                <div className={`absolute left-0 top-[7px] w-[15px] h-[15px] rounded-full border-2 ${
                    isCurrent(item.period)
                      ? "border-accent bg-accent"
                      : "border-[var(--color-fg-subtle)] bg-[var(--color-bg)]"
                  }`}
                />

                <div>
                  <div className="flex flex-col sm:flex-row sm:items-baseline sm:justify-between gap-x-4">
                    <h2 className="font-semibold text-[var(--color-fg)]">{item.role}</h2>
                    <div className="text-sm shrink-0 tabular-nums text-[var(--color-fg-subtle)] order-last sm:order-none">
                      {item.period}
                    </div>
                  </div>
                  <div className="text-sm font-medium text-[var(--color-fg-muted)]">{item.company}</div>
                  <p className="text-sm text-[var(--color-fg-muted)] mt-2 mb-3">{item.description}</p>
                  <Tags tags={item.tags} />
                </div>
              </div>
            ))}
          </div>
        </div>
      ) : (
        <p className="text-[var(--color-fg-subtle)] text-center py-12">{t("experience.empty")}</p>
      )}
    </div>
  );
}
