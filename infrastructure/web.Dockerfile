FROM node:22-alpine AS build
WORKDIR /src/apps/web
COPY apps/web/package*.json ./
RUN if [ -f package-lock.json ]; then npm ci --no-audit --no-fund; else npm install --no-audit --no-fund; fi
COPY packages/api-client /src/packages/api-client
COPY apps/web .
RUN npm run typecheck && npm run build
FROM node:22-alpine
WORKDIR /app
COPY --from=build /src/apps/web/.output ./
USER node
CMD ["node","server/index.mjs"]
