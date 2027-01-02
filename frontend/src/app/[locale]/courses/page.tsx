import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { getCategoryNames, getCourses } from "@/api/catalog";
import { Alert } from "@/components/Alert/Alert";
import { CourseGrid } from "@/components/CourseGrid/CourseGrid";
import { Pagination } from "@/components/Pagination/Pagination";
import { SearchForm } from "@/components/SearchForm/SearchForm";
import { redirect } from "@/i18n/navigation";
import { toLocale } from "@/i18n/locale";
import styles from "./page.module.css";

const PAGE_SIZE = 12;

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "CatalogPage" });
  return { title: t("title") };
}

// Catalog with search (prototype, screen 1.2; FR-CAT-01, FR-CAT-02).
export default async function CatalogPage({ params, searchParams }: Props) {
  const locale = toLocale((await params).locale);
  setRequestLocale(locale);
  const { q, page: pageParam } = await searchParams;
  const query = typeof q === "string" ? q.trim().slice(0, 100) : "";
  const page = toPage(pageParam);

  const [courses, categories] = await Promise.all([
    getCourses(query, page, PAGE_SIZE),
    getCategoryNames(locale),
  ]);
  const t = await getTranslations("CatalogPage");
  const errors = await getTranslations("Errors");

  const href = (target: number) => ({
    pathname: "/courses",
    query: { ...(query && { q: query }), ...(target > 1 && { page: target }) },
  });
  const pages = Math.ceil((courses.data?.total ?? 0) / PAGE_SIZE);
  if (pages > 0 && page > pages) {
    redirect({ href: href(pages), locale });
  }

  return (
    <div className={`container ${styles.catalog}`}>
      <div>
        <h1 className={styles.title}>{t("heading")}</h1>
        <p className={styles.subtitle}>{t("subtitle")}</p>
      </div>
      <SearchForm key={query} id="catalog-search" locale={locale} defaultValue={query} />
      {courses.error ? (
        <Alert kind="error">{errors(courses.error.code === "network_error" ? "network_error" : "unknown")}</Alert>
      ) : (
        <>
          <p className={styles.found}>
            {query === ""
              ? t("total", { count: courses.data.total })
              : t("found", { count: courses.data.total, query })}
          </p>
          <CourseGrid courses={courses.data.items} categories={categories} />
          <Pagination page={page} pages={pages} href={href} />
        </>
      )}
    </div>
  );
}

function toPage(value: unknown): number {
  const page = Number(value);
  return Number.isInteger(page) && page >= 1 && page <= 100_000 ? page : 1;
}
