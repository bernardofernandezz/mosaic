import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "export", // plain files in out/, for any static host
  basePath: process.env.NEXT_PUBLIC_BASE_PATH, // for a host that serves the site below a directory
  // The AGENTS.md of the repository is the only one.
  agentRules: false,
  experimental: { agentUpgrade: false },
};

export default nextConfig;
