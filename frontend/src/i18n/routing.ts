import { defineRouting } from "next-intl/routing";

// Languages of the interface (FR-UI-01). Every path starts with the language: /en/..., /ru/...
// For a path without a language (for example "/"), the proxy takes the language from the
// cookie, then from the browser settings (Accept-Language), and otherwise uses English.
export const routing = defineRouting({
  locales: ["en", "ru"],
  defaultLocale: "en",
  localeCookie: {
    // Remember the chosen language for a year, not only until the browser is closed.
    maxAge: 60 * 60 * 24 * 365,
  },
});
