import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Keep `next dev` from adding generated files to the project.
  agentRules: false,
  experimental: {
    agentUpgrade: false,
  },
};

export default nextConfig;
