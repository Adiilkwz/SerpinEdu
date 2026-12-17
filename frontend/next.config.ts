import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// Connects the translations (src/i18n/request.ts) to the application.
const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

// Address of the API application; Docker Compose sets it for the web container (DIP-29).
// Rewrites are read at build time, so API_URL must be set before `npm run build`.
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  // The Docker image (frontend/Dockerfile) sets BUILD_STANDALONE=true and runs the minimal server
  // from .next/standalone. Without it, `npm run build` and `npm run start` work as before.
  output: process.env.BUILD_STANDALONE === "true" ? "standalone" : undefined,
  // Keep `next dev` from adding generated files to the project.
  agentRules: false,
  experimental: {
    agentUpgrade: false,
  },
  // The browser calls the API on the same origin (/api/v1/...), and Next.js forwards the request
  // to the API application, so the HttpOnly refresh token cookie works (ADR-0009).
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: `${apiUrl}/api/v1/:path*`,
      },
    ];
  },
};

export default withNextIntl(nextConfig);
