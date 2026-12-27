# Jhol Hewres — Personal Website

Source code for my personal website, built with **Go** and **React** and served by a single binary.

## About

I'm Jhol Hewres, a Principal Software Engineer. This site has my blog, projects, experience and contact info, in English and Portuguese.

## Architecture

Go monolith + React SPA. The Go server embeds the built frontend via `go:embed`, serves the API and handles SPA routing. Posts, projects and experience are read from `content/` when the server starts. Likes, views and visits are JSON files in `data/`, so there is no database.

## Project Structure

```text
├── cmd/server/          # Entry point, embeds frontend
├── internal/
│   ├── server/          # HTTP server setup + routes
│   ├── handler/         # API handlers + SPA fallback
│   ├── content/         # Markdown/YAML loader + renderer
│   ├── middleware/      # HTTP middleware, page views
│   ├── analytics/       # Visit counts
│   ├── uaclass/         # User agent classification
│   ├── likes/           # Post likes
│   └── views/           # Post views
├── content/
│   ├── blog/            # Blog posts (EN/PT markdown with frontmatter)
│   ├── about.{en,pt}.md # About page content
│   ├── projects.{en,pt}.yaml
│   └── experience.{en,pt}.yaml
├── web/
│   ├── src/             # React + TypeScript + Tailwind CSS
│   └── public/          # Static assets
├── Makefile
└── Dockerfile
```

## Commands

| Command      | Action                                             |
| :----------- | :------------------------------------------------- |
| `make dev`   | Start dev servers (Vite HMR + Go API)              |
| `make build` | Build production binary to `bin/`                  |
| `make serve` | Build and run production server on `:8123`         |
| `make clean` | Remove build artifacts and dependencies            |

## Stack

- **Backend:** Go 1.25+, `net/http`, goldmark, yaml.v3
- **Frontend:** React 19, TypeScript, Tailwind CSS 4, React Router 7
- **Build:** Vite 6, `go:embed`
- **Deploy:** Single binary under PM2

## License

- **Blog Posts & Content:** [CC BY 4.0](http://creativecommons.org/licenses/by/4.0/)
- **Code:** MIT
