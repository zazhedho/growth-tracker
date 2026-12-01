const backend = new URL(process.env.BACKEND_URL || "http://127.0.0.1:8080");

if (!["http:", "https:"].includes(backend.protocol) || backend.username || backend.password ||
    backend.pathname !== "/" || backend.search || backend.hash) {
  throw new Error("BACKEND_URL must be an HTTP origin without credentials, path, query, or fragment.");
}

export default {
  output: "standalone",
  poweredByHeader: false,
  async rewrites() {
    return [{ source: "/api/:path*", destination: backend.origin + "/api/:path*" }];
  },
};
