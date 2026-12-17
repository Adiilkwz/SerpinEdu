# Image of the web application (DIP-29): a production build of Next.js in standalone mode, so
# the image holds only the files needed to run (.next/standalone).

# Node.js 24 (LTS), the same major version as in CI.
FROM node:24-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

FROM node:24-alpine AS build
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
# next.config.ts builds the standalone output only when BUILD_STANDALONE is "true".
ENV BUILD_STANDALONE=true
# Requests to /api/v1 are forwarded to API_URL. Rewrites are fixed at build time, so the address
# of the API inside Docker Compose is passed as a build argument.
ARG API_URL=http://api:8080
ENV API_URL=${API_URL}
COPY --from=deps /app/node_modules ./node_modules
COPY . .
# next/font downloads the font at this step, so the build needs internet access.
RUN npm run build

FROM node:24-alpine AS run
WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    HOSTNAME=0.0.0.0 \
    PORT=3000
# The standalone server and the static files. When a public/ folder is added to the project, it
# has to be copied here too (COPY --from=build /app/public ./public).
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build --chown=node:node /app/.next/static ./.next/static
# The application runs as the unprivileged user of the Node.js image.
USER node
EXPOSE 3000
CMD ["node", "server.js"]
