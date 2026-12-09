import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// Connects the translations (src/i18n/request.ts) to the application.
const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

const nextConfig: NextConfig = {
  // Keep `next dev` from adding generated files to the project.
  agentRules: false,
  experimental: {
    agentUpgrade: false,
  },
};

export default withNextIntl(nextConfig);
