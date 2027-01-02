import { getTranslations, setRequestLocale } from "next-intl/server";
import { getCategoryNames, getCourses } from "@/api/catalog";
import { Alert } from "@/components/Alert/Alert";
import { CourseGrid } from "@/components/CourseGrid/CourseGrid";
import { SearchForm } from "@/components/SearchForm/SearchForm";
import { Link } from "@/i18n/navigation";
import { toLocale } from "@/i18n/locale";
import styles from "./page.module.css";

// The courses are read for every request, not when the application is built.
export const dynamic = "force-dynamic";

type Props = {
  params: Promise<{ locale: string }>;
};

// Home page (prototype, screen 1.1). Of the collections of FR-CAT-04 it shows new courses;
// popular and top-rated courses are added later.
export default async function HomePage({ params }: Props) {
  const locale = toLocale((await params).locale);
  setRequestLocale(locale);
  const [courses, categories] = await Promise.all([getCourses("", 1, 4), getCategoryNames(locale)]);
  const t = await getTranslations("HomePage");
  const errors = await getTranslations("Errors");

  return (
    <div className={`container ${styles.home}`}>
      <section className={styles.hero} aria-labelledby="home-title">
        <h1 id="home-title" className={styles.title}>
          {t("title")}
        </h1>
        <p className={styles.subtitle}>{t("subtitle")}</p>
        <SearchForm id="home-search" locale={locale} variant="hero" />
      </section>
      <section className={styles.collection} aria-labelledby="new-courses">
        <div className={styles.collectionHeader}>
          <h2 id="new-courses" className={styles.collectionTitle}>
            {t("newCourses")}
          </h2>
          <Link href="/courses" className={styles.seeAll}>
            {t("seeAll")}
          </Link>
        </div>
        {courses.error ? (
          <Alert kind="error">{errors(courses.error.code === "network_error" ? "network_error" : "unknown")}</Alert>
        ) : courses.data.items.length === 0 ? (
          <p className={styles.note}>{t("noCourses")}</p>
        ) : (
          <CourseGrid courses={courses.data.items} categories={categories} />
        )}
      </section>
    </div>
  );
}
