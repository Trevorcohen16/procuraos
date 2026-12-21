import type { NextConfig } from "next";

const backendURL = process.env.BACKEND_API_URL?.replace(/\/$/, "");

const nextConfig: NextConfig = {
  poweredByHeader: false,
  async rewrites() {
    if (!backendURL) return [];
    return [
      { source: "/auth/:path*", destination: `${backendURL}/auth/:path*` },
      { source: "/organizations", destination: `${backendURL}/organizations` },
      { source: "/organizations/:path*", destination: `${backendURL}/organizations/:path*` },
      { source: "/invitations/:path*", destination: `${backendURL}/invitations/:path*` },
    ];
  },
};

export default nextConfig;
