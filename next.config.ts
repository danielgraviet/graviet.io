import type { NextConfig } from "next";

/**
 * Site-wide security headers.
 *
 * The CSP allows inline scripts/styles because Next.js hydration requires
 * them (a nonce-based CSP would need middleware changes), but still blocks
 * loading scripts/styles from other origins. Scoped entries below relax
 * specific directives for pages that need third-party resources.
 */
function contentSecurityPolicy(directives: Record<string, string> = {}) {
  const base: Record<string, string> = {
    "default-src": "'self'",
    "script-src": "'self' 'unsafe-inline'",
    "style-src": "'self' 'unsafe-inline'",
    "img-src": "'self' data: https:",
    "font-src": "'self' data:",
    "connect-src": "'self'",
    "media-src": "'self'",
    "frame-src": "'none'",
    "frame-ancestors": "'none'",
    "base-uri": "'self'",
    "form-action": "'self'",
    "object-src": "'none'",
    ...directives,
  };

  return Object.entries(base)
    .map(([directive, value]) => `${directive} ${value}`)
    .join("; ");
}

const securityHeaders = (csp: string) => [
  { key: "Content-Security-Policy", value: csp },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
  {
    key: "Strict-Transport-Security",
    value: "max-age=31536000; includeSubDomains",
  },
];

const nextConfig: NextConfig = {
  turbopack: {
    root: __dirname,
  },
  async headers() {
    return [
      {
        source: "/:path*",
        headers: securityHeaders(contentSecurityPolicy()),
      },
      {
        // Plaid Link loads its script from cdn.plaid.com and runs the
        // link flow in a plaid.com iframe.
        source: "/tools/budget/:path*",
        headers: securityHeaders(
          contentSecurityPolicy({
            "script-src": "'self' 'unsafe-inline' https://cdn.plaid.com",
            "connect-src": "'self' https://cdn.plaid.com https://*.plaid.com",
            "frame-src": "https://cdn.plaid.com https://*.plaid.com",
          }),
        ),
      },
      {
        // The standalone Daytona demo page styles itself with Google Fonts.
        source: "/daytona-search-demo",
        headers: securityHeaders(
          contentSecurityPolicy({
            "style-src": "'self' 'unsafe-inline' https://fonts.googleapis.com",
            "font-src": "'self' data: https://fonts.gstatic.com",
          }),
        ),
      },
    ];
  },
};

export default nextConfig;
