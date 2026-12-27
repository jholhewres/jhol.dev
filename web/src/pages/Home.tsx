import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PostCard, { type PostSummary } from "../components/PostCard";
import { type Project } from "../components/ProjectCard";
import { PostListSkeleton } from "../components/Skeleton";
import SiteNav from "../components/SiteNav";
import SocialLinks, { external } from "../components/SocialLinks";

const RECENT_POSTS = 5;

export default function Home() {
  const { lang, t } = useLanguage();
  const [posts, setPosts] = useState<PostSummary[]>([]);
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  useSEO({ url: "/" });

  useEffect(() => {
    const list = (url: string) =>
      fetch(url)
        .then((r) => r.json())
        .then((data) => (Array.isArray(data) ? data : []))
        .catch(() => []);

    setLoading(true);
    Promise.all([list(`/api/posts?lang=${lang}`), list(`/api/projects?lang=${lang}`)])
      .then(([p, pr]) => {
        setPosts(p.slice(0, RECENT_POSTS));
        setProjects(pr.filter((x: Project) => x.featured));
      })
      .finally(() => setLoading(false));
  }, [lang]);

  const [latest, ...recent] = posts;

  return (
    <div>
      <SiteNav />

      <section className="mt-12 mb-14 flex flex-col-reverse sm:flex-row sm:items-center sm:justify-between gap-6">
        <div>
          <h1 className="text-3xl font-bold tracking-tight text-[var(--color-fg)]">Jhol Hewres</h1>
          <p className="mt-1 font-medium text-[var(--color-fg-muted)]">{t("home.headline")}</p>
          <p className="mt-4 mb-4 max-w-[46ch] text-[var(--color-fg-muted)]">{t("home.subtitle")}</p>
          <SocialLinks />
        </div>
        <img
          src="/avatar.jpg"
          alt="Jhol Hewres"
          width={128}
          height={128}
          className="w-24 h-24 sm:w-32 sm:h-32 shrink-0 rounded-full object-cover border-2 border-[var(--color-border)]"
        />
      </section>

      {loading ? (
        <PostListSkeleton count={4} />
      ) : (
        <div className="animate-fade-in">
          {projects.length > 0 && (
            <section className="mb-14">
              <SectionHeader title={t("projects.title")} to="/projects" more={t("home.view_projects")} />
              <ul className="border-t border-[var(--color-border)] divide-y divide-[var(--color-border)]">
                {projects.map((p) => (
                  <li key={p.name}>
                    <a
                      href={p.url}
                      {...external(p.url)}
                      className="group grid sm:grid-cols-[9rem_1fr] gap-x-4 gap-y-0.5 py-3 rounded"
                    >
                      <span className="font-semibold text-[var(--color-fg)] group-hover:text-accent transition-colors">
                        {p.name}
                      </span>
                      <span className="text-sm leading-6 text-[var(--color-fg-muted)]">{firstSentence(p.description)}</span>
                    </a>
                  </li>
                ))}
              </ul>
            </section>
          )}

          {latest && (
            <section>
              <SectionHeader title={t("home.recent_posts")} to="/blog" more={t("home.view_all")} />
              <PostCard post={latest} featured />
              <div className="mt-2 divide-y divide-[var(--color-border)]">
                {recent.map((post) => (
                  <PostCard key={post.slug} post={post} />
                ))}
              </div>
            </section>
          )}
        </div>
      )}
    </div>
  );
}

function SectionHeader({ title, to, more }: { title: string; to: string; more: string }) {
  return (
    <div className="flex items-baseline justify-between gap-4 mb-4">
      <h2 className="section-title">{title}</h2>
      <Link to={to} className="text-sm text-accent hover:text-accent-hover transition-colors">
        {more} &rarr;
      </Link>
    </div>
  );
}

function firstSentence(text: string) {
  return text.match(/^.*?[.:](?=\s|$)/)?.[0].replace(/:$/, ".") ?? text;
}
