import Tags from "./Tags";

export interface Project {
  name: string;
  description: string;
  tags: string[];
  url: string;
  featured: boolean;
}

export default function ProjectCard({ project, compact = false }: { project: Project; compact?: boolean }) {
  return (
    <a
      href={project.url}
      target="_blank"
      rel="noopener noreferrer"
      className={`group flex flex-col h-full rounded-xl border border-[var(--color-border)] bg-[var(--color-card)] hover:border-accent transition-colors ${
        compact ? "p-4" : "p-5"
      }`}
    >
      <div className="flex items-center justify-between gap-3">
        <h3
          className={`font-semibold text-[var(--color-fg)] group-hover:text-accent transition-colors ${
            compact ? "" : "text-lg tracking-tight"
          }`}
        >
          {project.name}
        </h3>
        <svg
          className="w-4 h-4 text-[var(--color-fg-subtle)] group-hover:text-accent transition-colors shrink-0"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
          aria-hidden="true"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 17L17 7M9 7h8v8" />
        </svg>
      </div>
      <p className="mt-1.5 mb-3 text-sm text-[var(--color-fg-muted)]">{project.description}</p>
      <Tags tags={compact ? project.tags?.slice(0, 3) : project.tags} className="mt-auto" />
    </a>
  );
}
