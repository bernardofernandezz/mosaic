import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "export", // plain files in out/, for any static host
  // The AGENTS.md of the repository is the only one.
  agentRules: false,
  experimental: { agentUpgrade: false },
};

export default nextConfig;
