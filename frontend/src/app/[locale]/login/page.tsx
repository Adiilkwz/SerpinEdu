import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { use } from "react";
import { PagePlaceholder } from "@/components/PagePlaceholder/PagePlaceholder";
import { toLocale } from "@/i18n/locale";

type Props = {
  params: Promise<{ locale: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "LogInPage" });
  return { title: t("title") };
}

// Login page (FR-ACC-03). The form is added with authentication.
export default function LogInPage({ params }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const t = useTranslations("LogInPage");

  return <PagePlaceholder title={t("title")} text={t("text")} />;
}
