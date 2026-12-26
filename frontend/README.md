# fluenx frontend

SvelteKit (Svelte 5 + TypeScript + Vite) frontend for fluenx, a spoken
language fluency trainer. Builds to a static SPA via `@sveltejs/adapter-static`.

## Developing

```sh
npm install

# start the dev server via Task, or directly with npm
task run
npm run dev
```

## Linting

```sh
# lint with ESLint, via Task or directly with npm
task lint:check
npm run lint
```

## Building

```sh
# Static production bundle in build/
npm run build

# Preview the production build locally
npm run preview

# Type-check
npm run check
```

## Docker

The multi-stage `Dockerfile` compiles the app in a Node stage and ships only
the static assets, served by nginx (see `nginx.conf` for the SPA fallback and
cache headers). The final image contains no `node_modules` or source code.

```sh
# Build the image (tagged "dev" by default) via Task
task build:docker

# Or with an explicit version tag
task build:docker VERSION=1.2.3

# Plain Docker, if you prefer
docker build -t fluenx-frontend .
docker run --rm -p 8080:80 fluenx-frontend
```
