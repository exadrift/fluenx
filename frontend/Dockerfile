# syntax=docker/dockerfile:1

# ---- Stage 1: build the static production bundle ----
FROM node:26-alpine AS build
WORKDIR /app

# Install dependencies first so this layer is reused until package files change
COPY package.json package-lock.json .npmrc ./
RUN npm ci

# Copy the source and build. The adapter-static SPA fallback shell ("spa")
# is renamed to index.html so nginx can serve it at / and as the fallback
# for client-side routes.
COPY . .
RUN npm run build && mv build/spa build/index.html

# ---- Stage 2: serve the static bundle with nginx ----
# Only the compiled assets from stage 1 end up in the final image:
# no node_modules, no source code, no build toolchain.
FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/build /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]