"use client";

import { useLocale, useTranslations } from "next-intl";
import { Link, usePathname } from "@/i18n/navigation";
import { routing } from "@/i18n/routing";
import styles from "./LocaleSwitcher.module.css";

// EN/RU switch (FR-UI-01). It opens the same page in the other language; the proxy then
// saves the choice in the language cookie.
export function LocaleSwitcher() {
  const t = useTranslations("LocaleSwitcher");
  const current = useLocale();
  const pathname = usePathname();

  return (
    <nav aria-label={t("label")} className={styles.switcher}>
      {routing.locales.map((locale) => {
        const isCurrent = locale === current;
        return (
          <Link
            key={locale}
            href={pathname}
            locale={locale}
            hrefLang={locale}
            lang={locale}
            aria-label={`${locale.toUpperCase()}, ${t(locale)}`}
            aria-current={isCurrent ? "true" : undefined}
            className={isCurrent ? `${styles.option} ${styles.current}` : styles.option}
          >
            {locale.toUpperCase()}
          </Link>
        );
      })}
    </nav>
  );
}
