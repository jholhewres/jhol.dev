import { createContext, useContext, useState, useEffect, ReactNode } from "react";

type Lang = "en" | "pt";

interface LanguageContextType {
  lang: Lang;
  setLang: (lang: Lang) => void;
  t: (key: string) => string;
}

const translations: Record<string, Record<Lang, string>> = {
  "nav.label": { en: "Main", pt: "Principal" },
  "nav.switch_language": { en: "Ver em português", pt: "View in English" },
  "nav.about": { en: "About", pt: "Sobre" },
  "nav.blog": { en: "Blog", pt: "Blog" },
  "nav.projects": { en: "Projects", pt: "Projetos" },
  "nav.experience": { en: "Experience", pt: "Experiência" },
  "nav.contact": { en: "Contact", pt: "Contato" },
  "home.headline": {
    en: "Principal Software Engineer",
    pt: "Principal Software Engineer",
  },
  "home.subtitle": {
    en: "I build open source tools for coding agents and AI systems that run in production, with Go, Rust and TypeScript.",
    pt: "Faço ferramentas open source para agentes de código e sistemas de IA que rodam em produção, com Go, Rust e TypeScript.",
  },
  "home.recent_posts": { en: "Recent Posts", pt: "Posts Recentes" },
  "home.view_projects": { en: "View all projects", pt: "Ver todos os projetos" },
  "home.view_all": { en: "View all posts", pt: "Ver todos os posts" },
  "blog.title": { en: "Blog", pt: "Blog" },
  "blog.reading_time": { en: "min read", pt: "min de leitura" },
  "projects.title": { en: "Projects", pt: "Projetos" },
  "projects.featured": { en: "Featured", pt: "Destaque" },
  "projects.others": { en: "Other projects", pt: "Outros projetos" },
  "projects.empty": { en: "No projects yet.", pt: "Nenhum projeto ainda." },
  "experience.empty": { en: "No experience listed.", pt: "Nenhuma experiência listada." },
  "blog.intro": {
    en: "Notes on coding agents, memory, workflow and what I learn building tools.",
    pt: "Notas sobre agentes de código, memória, fluxo de trabalho e o que aprendo construindo ferramentas.",
  },
  "blog.all": { en: "All", pt: "Todos" },
  "blog.more_tags": { en: "More tags", pt: "Mais tags" },
  "blog.fewer_tags": { en: "Fewer tags", pt: "Menos tags" },
  "blog.read": { en: "Read", pt: "Ler" },
  "blog.exit": { en: "Exit", pt: "Sair" },
  "blog.view": { en: "view", pt: "visualização" },
  "blog.views": { en: "views", pt: "visualizações" },
  "projects.intro": {
    en: "Tools I build and maintain. Most of them are for people who work with coding agents.",
    pt: "Ferramentas que construo e mantenho. A maior parte é para quem trabalha com agentes de código.",
  },
  "blog.empty": { en: "No posts yet.", pt: "Nenhum post ainda." },
  "blog.not_found": { en: "Post not found", pt: "Post não encontrado" },
  "blog.reading_mode": { en: "Reading mode", pt: "Modo leitura" },
  "blog.exit_reading_mode": { en: "Exit reading mode", pt: "Sair do modo leitura" },
  "blog.like": { en: "Like this post", pt: "Curtir este post" },
  "blog.liked": { en: "Liked", pt: "Curtido" },
  "notfound.message": { en: "Page not found.", pt: "Página não encontrada." },
  "notfound.back": { en: "Back to home", pt: "Voltar ao início" },
  "theme.label": { en: "Theme", pt: "Tema" },
  "theme.system": { en: "Auto", pt: "Automático" },
  "theme.light": { en: "Light", pt: "Claro" },
  "theme.dark": { en: "Dark", pt: "Escuro" },
  "theme.hint": { en: "click to change", pt: "clique para mudar" },
  "seo.default": {
    en: "Principal Software Engineer. I build open source tools for coding agents and AI systems that run in production.",
    pt: "Principal Software Engineer. Faço ferramentas open source para agentes de código e sistemas de IA que rodam em produção.",
  },
  "seo.about": {
    en: "About Jhol Hewres, Principal Software Engineer.",
    pt: "Sobre Jhol Hewres, Principal Software Engineer.",
  },
  "seo.blog": {
    en: "Articles about AI engineering, coding agents, Go and software architecture.",
    pt: "Artigos sobre engenharia de IA, agentes de código, Go e arquitetura de software.",
  },
  "seo.projects": {
    en: "Open source projects and tools built by Jhol Hewres.",
    pt: "Projetos open source e ferramentas feitos por Jhol Hewres.",
  },
  "seo.experience": {
    en: "Professional experience of Jhol Hewres.",
    pt: "Experiência profissional de Jhol Hewres.",
  },
  "seo.contact": { en: "Get in touch with Jhol Hewres.", pt: "Entre em contato com Jhol Hewres." },
  "experience.title": { en: "Experience", pt: "Experiência" },
  "contact.title": { en: "Contact", pt: "Contato" },
  "contact.subtitle": {
    en: "Feel free to reach out. I'd love to hear from you.",
    pt: "Fique à vontade para entrar em contato.",
  },
  "contact.success": {
    en: "Message sent! I'll get back to you soon.",
    pt: "Mensagem enviada! Retornarei em breve.",
  },
  "contact.or_email": {
    en: "Or email me directly at",
    pt: "Ou me envie um email diretamente em",
  },
  "footer.built_with": { en: "Built with Go & React", pt: "Feito com Go & React" },
};

const LanguageContext = createContext<LanguageContextType | null>(null);

function detectLanguage(): Lang {
  const stored = localStorage.getItem("lang");
  if (stored === "en" || stored === "pt") return stored;
  return "en";
}

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [lang, setLangState] = useState<Lang>(detectLanguage);

  const setLang = (l: Lang) => {
    setLangState(l);
    localStorage.setItem("lang", l);
  };

  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);

  const t = (key: string): string => {
    return translations[key]?.[lang] ?? key;
  };

  return (
    <LanguageContext.Provider value={{ lang, setLang, t }}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage() {
  const ctx = useContext(LanguageContext);
  if (!ctx) throw new Error("useLanguage must be used within LanguageProvider");
  return ctx;
}
