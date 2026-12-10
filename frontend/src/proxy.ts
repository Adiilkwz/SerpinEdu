import createMiddleware from "next-intl/middleware";
import { routing } from "./i18n/routing";

// Adds the language to paths without one (/ → /en or /ru) and remembers it in a cookie.
export default createMiddleware(routing);

export const config = {
  // All paths except the API, Next.js internals and files with an extension (e.g. favicon.ico).
  matcher: "/((?!api|_next|_vercel|.*\\..*).*)",
};
