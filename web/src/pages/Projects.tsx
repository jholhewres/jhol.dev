import { useEffect, useState } from "react";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PageHeader from "../components/PageHeader";
import ProjectCard, { type Project } from "../components/ProjectCard";
import { ProjectListSkeleton } from "../components/Skeleton";

export default function Projects() {
  const { lang, t } = useLanguage();
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  useSEO({ title: t("nav.projects"), description: t("seo.projects"), url: "/projects" });

  useEffect(() => {
    setLoading(true);
    fetch(`/api/projects?lang=${lang}`)
      .then((r) => r.json())
      .then((data) => setProjects(Array.isArray(data) ? data : []))
      .catch(() => setProjects([]))
      .finally(() => setLoading(false));
  }, [lang]);

  const featured = projects.filter((p) => p.featured);
  const others = projects.filter((p) => !p.featured);

  return (
    <div>
      <PageHeader title={t("projects.title")} intro={t("projects.intro")} />

      {loading ? (
        <ProjectListSkeleton count={4} />
      ) : (
        <div className="animate-fade-in">
          {featured.length > 0 && (
            <section className="mb-14">
              <h2 className="section-title mb-4">{t("projects.featured")}</h2>
              <div className="grid gap-4">
                {featured.map((p) => (
                  <ProjectCard key={p.name} project={p} />
                ))}
              </div>
            </section>
          )}

          {others.length > 0 && (
            <section>
              <h2 className="section-title mb-4">{t("projects.others")}</h2>
              <div className="grid sm:grid-cols-2 gap-4">
                {others.map((p) => (
                  <ProjectCard key={p.name} project={p} compact />
                ))}
              </div>
            </section>
          )}

          {projects.length === 0 && (
            <p className="text-[var(--color-fg-subtle)] text-center py-12">{t("projects.empty")}</p>
          )}
        </div>
      )}
    </div>
  );
}
