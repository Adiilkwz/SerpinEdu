import { routing } from "@/i18n/routing";
import messages from "../messages/en.json";

// Types for next-intl: only "en" and "ru" are valid languages, and every translation key used
// in the code must exist in en.json. ru.json is checked against en.json by `npm run check:messages`.
declare module "next-intl" {
  interface AppConfig {
    Locale: (typeof routing.locales)[number];
    Messages: typeof messages;
  }
}
