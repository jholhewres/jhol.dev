import { useEffect, useState } from "react";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import BackNav from "../components/BackNav";
import { ProjectListSkeleton } from "../components/Skeleton";

interface Project {
  name: string;
  description: string;
  tags: string[];
  url: string;
  featured: boolean;
}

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
    <div className="py-8">
      <BackNav />
      <h1 className="text-2xl font-bold mb-6">{t("projects.title")}</h1>

      {loading ? (
        <ProjectListSkeleton count={4} />
      ) : (
        <div className="animate-fade-in">
          {featured.length > 0 && (
            <div className="mb-10">
              <h2 className="text-sm font-medium text-[var(--color-fg-subtle)] uppercase tracking-wide mb-4">
                {t("projects.featured")}
              </h2>
              <div className="grid gap-4">
                {featured.map((p) => (
                  <ProjectCard key={p.name} project={p} />
                ))}
              </div>
            </div>
          )}

          {others.length > 0 && (
            <div>
              <h2 className="text-sm font-medium text-[var(--color-fg-subtle)] uppercase tracking-wide mb-4">
                {t("projects.others")}
              </h2>
              <div className="grid gap-4">
                {others.map((p) => (
                  <ProjectCard key={p.name} project={p} />
                ))}
              </div>
            </div>
          )}

          {projects.length === 0 && (
            <p className="text-[var(--color-fg-subtle)] text-center py-12">{t("projects.empty")}</p>
          )}
        </div>
      )}
    </div>
  );
}

function ProjectCard({ project }: { project: Project }) {
  return (
    <a
      href={project.url}
      target="_blank"
      rel="noopener noreferrer"
      className="block border border-[var(--color-border-subtle)] rounded-lg p-4 hover:border-[var(--color-border)] transition-colors group"
    >
      <div className="flex items-start justify-between gap-3">
        <div>
          <h3 className="font-semibold text-[var(--color-fg)] group-hover:text-accent transition-colors">
            {project.name}
          </h3>
          <p className="text-sm text-[var(--color-fg-muted)] mt-1">{project.description}</p>
          {project.tags && project.tags.length > 0 && (
            <div className="flex flex-wrap gap-1.5 mt-2">
              {project.tags.map((tag) => (
                <span
                  key={tag}
                  className="text-xs bg-[var(--color-border-subtle)] text-[var(--color-fg-muted)] px-2 py-0.5 rounded"
                >
                  {tag}
                </span>
              ))}
            </div>
          )}
        </div>
        <svg
          className="w-4 h-4 text-[var(--color-fg-subtle)] group-hover:text-accent transition-colors shrink-0 mt-1"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeWidth={2}
            d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14"
          />
        </svg>
      </div>
    </a>
  );
}
