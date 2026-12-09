import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { use } from "react";
import { PagePlaceholder } from "@/components/PagePlaceholder/PagePlaceholder";
import { toLocale } from "@/i18n/locale";

type Props = {
  params: Promise<{ locale: string; courseId: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "CoursePage" });
  return { title: t("title") };
}

// Course page (prototype, screen 1.3; FR-CAT-05). The data comes from GET /courses/{course_id} later.
export default function CoursePage({ params }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const t = useTranslations("CoursePage");

  return <PagePlaceholder title={t("title")} text={t("text")} />;
}
