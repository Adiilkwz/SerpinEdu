import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { use } from "react";
import { PagePlaceholder } from "@/components/PagePlaceholder/PagePlaceholder";
import { toLocale } from "@/i18n/locale";

type Props = {
  params: Promise<{ locale: string; lessonId: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "LessonPage" });
  return { title: t("title") };
}

// Lesson page (prototype, screen 3.1; FR-LRN-03). The data comes from GET /lessons/{lesson_id} later.
export default function LessonPage({ params }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const t = useTranslations("LessonPage");

  return <PagePlaceholder title={t("title")} text={t("text")} />;
}
