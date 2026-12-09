import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { use } from "react";
import { PagePlaceholder } from "@/components/PagePlaceholder/PagePlaceholder";
import { SearchForm } from "@/components/SearchForm/SearchForm";
import { toLocale } from "@/i18n/locale";

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "CatalogPage" });
  return { title: t("title") };
}

// Catalog (prototype, screen 1.2; FR-CAT-01, FR-CAT-02). The list comes from GET /courses later.
export default function CatalogPage({ params, searchParams }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const { q } = use(searchParams);
  const query = typeof q === "string" ? q.trim() : "";
  const t = useTranslations("CatalogPage");

  return (
    <PagePlaceholder title={t("title")} text={t("text")}>
      <SearchForm id="catalog-search" locale={locale} defaultValue={query} />
      {query !== "" && <p>{t("searchFor", { query })}</p>}
    </PagePlaceholder>
  );
}
