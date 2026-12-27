import { Link } from "react-router-dom";
import { useLanguage } from "../context/LanguageContext";

export interface PostSummary {
  slug: string;
  title: string;
  date: string;
  tags: string[];
  summary: string;
  reading_time: number;
  thumb?: string;
}

export default function PostCard({ post, featured = false }: { post: PostSummary; featured?: boolean }) {
  const { lang, t } = useLanguage();
  const withCover = featured && post.thumb;

  const meta = (
    <div className="flex items-center gap-2 text-xs text-[var(--color-fg-subtle)]">
      <time dateTime={post.date}>
        {new Date(post.date + "T00:00:00").toLocaleDateString(lang === "pt" ? "pt-BR" : "en-US", {
          year: "numeric",
          month: "short",
          day: "numeric",
        })}
      </time>
      <span aria-hidden="true">&middot;</span>
      <span>
        {post.reading_time} {t("blog.reading_time")}
      </span>
    </div>
  );

  if (featured) {
    return (
      <article className="group">
        <Link
          to={`/blog/${post.slug}`}
          className="block overflow-hidden rounded-xl border border-[var(--color-border)] bg-[var(--color-card)] hover:border-accent transition-colors"
        >
          {withCover && (
            <img
              src={post.thumb}
              alt=""
              width={720}
              height={405}
              className="w-full aspect-video object-cover border-b border-[var(--color-border)]"
            />
          )}
          <div className="p-5">
            {meta}
            <h3 className="mt-1.5 text-xl font-semibold leading-snug tracking-tight text-balance text-[var(--color-fg)] group-hover:text-accent transition-colors">
              {post.title}
            </h3>
            <p className="mt-2 text-sm text-[var(--color-fg-muted)]">{post.summary}</p>
          </div>
        </Link>
      </article>
    );
  }

  return (
    <article className="group">
      <Link to={`/blog/${post.slug}`} className="flex items-start gap-4 py-5 rounded">
        <div className="min-w-0 flex-1">
          {meta}
          <h3 className="mt-1 font-semibold leading-snug text-[var(--color-fg)] group-hover:text-accent transition-colors">
            {post.title}
          </h3>
          <p className="mt-1 text-sm text-[var(--color-fg-muted)] line-clamp-2">{post.summary}</p>
        </div>
        {post.thumb && (
          <img
            src={post.thumb}
            alt=""
            width={720}
            height={405}
            loading="lazy"
            className="hidden sm:block w-36 mt-1 shrink-0 aspect-video object-cover rounded-md border border-[var(--color-border)]"
          />
        )}
      </Link>
    </article>
  );
}
