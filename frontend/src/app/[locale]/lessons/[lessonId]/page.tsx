import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { toLocale } from "@/i18n/locale";
import { LessonView } from "./LessonView";

type Props = {
  params: Promise<{ locale: string; lessonId: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "LessonPage" });
  return { title: t("title") };
}

// Lesson page (prototype, screen 3.1; FR-LRN-03 – FR-LRN-05, FR-LRN-07). Questions to the
// lesson are added later.
export default async function LessonPage({ params }: Props) {
  const { locale, lessonId } = await params;
  setRequestLocale(toLocale(locale));
  return <LessonView lessonId={lessonId} />;
}
