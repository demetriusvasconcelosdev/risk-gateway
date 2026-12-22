module.exports = {
  devIndicators: false,
  experimental: { cpus: 2 },
  async rewrites() {
    return [
      { source: "/docs", destination: "/docs.html" },
      {
        source: "/api/:path*",
        destination:
          (process.env.BACKEND || "http://127.0.0.1:8080") + "/:path*",
      },
    ];
  },
};
