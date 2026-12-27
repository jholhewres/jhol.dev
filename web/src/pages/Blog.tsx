import { useEffect, useMemo, useState } from "react";
import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PageHeader from "../components/PageHeader";
import PostCard, { type PostSummary } from "../components/PostCard";
import { PostListSkeleton } from "../components/Skeleton";

const TOP_TAGS = 7;

export default function Blog() {
  const { lang, t } = useLanguage();
  const [posts, setPosts] = useState<PostSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [filterTag, setFilterTag] = useState<string | null>(null);
  const [allTags, setAllTags] = useState(false);
  useSEO({ title: t("nav.blog"), description: t("seo.blog"), url: "/blog" });

  useEffect(() => {
    setLoading(true);
    fetch(`/api/posts?lang=${lang}`)
      .then((r) => r.json())
      .then((data) => setPosts(Array.isArray(data) ? data : []))
      .catch(() => setPosts([]))
      .finally(() => setLoading(false));
  }, [lang]);

  const tags = useMemo(() => {
    const count = new Map<string, number>();
    posts.forEach((p) => p.tags?.forEach((tag) => count.set(tag, (count.get(tag) ?? 0) + 1)));
    return [...count].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([tag]) => tag);
  }, [posts]);
  const shownTags = tags.filter((tag, i) => allTags || i < TOP_TAGS || tag === filterTag);

  const latest = filterTag ? undefined : posts[0];
  const years = useMemo(() => {
    const rest = filterTag ? posts.filter((p) => p.tags?.includes(filterTag)) : posts.slice(1);
    const byYear = new Map<string, PostSummary[]>();
    rest.forEach((p) => {
      const year = p.date.slice(0, 4);
      byYear.set(year, [...(byYear.get(year) ?? []), p]);
    });
    return [...byYear];
  }, [posts, filterTag]);

  const chip = (active: boolean) =>
    `text-xs px-2.5 py-1 rounded-full border transition-colors ${
      active
        ? "bg-[var(--color-fg)] border-[var(--color-fg)] text-[var(--color-bg)]"
        : "border-[var(--color-border)] text-[var(--color-fg-muted)] hover:border-[var(--color-fg-subtle)] hover:text-[var(--color-fg)]"
    }`;

  return (
    <div>
      <PageHeader title={t("blog.title")} intro={t("blog.intro")} />

      {loading ? (
        <PostListSkeleton count={5} />
      ) : (
        <div className="animate-fade-in">
          {tags.length > 0 && (
            <div className="flex flex-wrap gap-2 mb-8">
              <button onClick={() => setFilterTag(null)} aria-pressed={!filterTag} className={chip(!filterTag)}>
                {t("blog.all")}
              </button>
              {shownTags.map((tag) => (
                <button
                  key={tag}
                  onClick={() => setFilterTag(tag === filterTag ? null : tag)}
                  aria-pressed={tag === filterTag}
                  className={chip(tag === filterTag)}
                >
                  {tag}
                </button>
              ))}
              {tags.length > TOP_TAGS && (
                <button
                  onClick={() => setAllTags(!allTags)}
                  aria-expanded={allTags}
                  className="text-xs px-1.5 py-1 rounded text-accent hover:text-accent-hover transition-colors"
                >
                  {allTags ? t("blog.fewer_tags") : t("blog.more_tags")}
                </button>
              )}
            </div>
          )}

          {latest && <PostCard post={latest} featured />}

          {years.map(([year, list]) => (
            <section key={year} className="mt-10">
              <h2 className="section-title pb-2 border-b border-[var(--color-border)]">{year}</h2>
              <div className="divide-y divide-[var(--color-border)]">
                {list.map((post) => (
                  <PostCard key={post.slug} post={post} />
                ))}
              </div>
            </section>
          ))}

          {posts.length === 0 && (
            <p className="text-[var(--color-fg-subtle)] text-center py-12">{t("blog.empty")}</p>
          )}
        </div>
      )}
    </div>
  );
}
