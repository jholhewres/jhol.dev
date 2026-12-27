import { useLanguage } from "../context/LanguageContext";
import { useSEO } from "../hooks/useSEO";
import PageHeader from "../components/PageHeader";
import { SOCIAL_LINKS, external } from "../components/SocialLinks";

export default function Contact() {
  const { t } = useLanguage();
  useSEO({ title: t("nav.contact"), description: t("seo.contact"), url: "/contact" });

  const email = SOCIAL_LINKS.filter((l) => l.label === "Email");
  const others = SOCIAL_LINKS.filter((l) => l.label !== "Email");

  return (
    <div>
      <PageHeader title={t("contact.title")} intro={t("contact.subtitle")} />

      <ul className="border-y border-[var(--color-border)] divide-y divide-[var(--color-border)]">
        {[...email, ...others].map((link) => (
          <li key={link.label}>
            <a
              href={link.href}
              {...external(link.href)}
              className="group flex items-center gap-4 py-4 rounded text-[var(--color-fg-subtle)] hover:text-accent transition-colors"
            >
              {link.icon}
              <span className="w-20 text-sm">{link.label}</span>
              <span className="font-medium text-[var(--color-fg)] group-hover:text-accent transition-colors">
                {link.text}
              </span>
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}
