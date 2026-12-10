import { useTranslations } from "next-intl";
import { setRequestLocale } from "next-intl/server";
import { use } from "react";
import { SearchForm } from "@/components/SearchForm/SearchForm";
import { toLocale } from "@/i18n/locale";
import styles from "./page.module.css";

type Props = {
  params: Promise<{ locale: string }>;
};

// Home page (prototype, screen 1.1). The course collections (FR-CAT-04) are added later.
export default function HomePage({ params }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const t = useTranslations("HomePage");

  return (
    <div className={`container ${styles.home}`}>
      <section className={styles.hero} aria-labelledby="home-title">
        <h1 id="home-title" className={styles.title}>
          {t("title")}
        </h1>
        <p className={styles.subtitle}>{t("subtitle")}</p>
        <SearchForm id="home-search" locale={locale} variant="hero" />
      </section>
      <p className={styles.note}>{t("collections")}</p>
    </div>
  );
}
