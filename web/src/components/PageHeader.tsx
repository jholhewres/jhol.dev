import SiteNav from "./SiteNav";

export default function PageHeader({ title, intro }: { title: string; intro?: string }) {
  return (
    <>
      <SiteNav />
      <div className="mt-12 mb-10">
        <h1 className="text-3xl font-bold tracking-tight text-[var(--color-fg)]">{title}</h1>
        {intro && <p className="mt-2 text-[var(--color-fg-muted)]">{intro}</p>}
      </div>
    </>
  );
}
