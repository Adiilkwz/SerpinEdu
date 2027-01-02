import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { notFound } from "next/navigation";
import { cache } from "react";
import { getCategoryNames, getCourse } from "@/api/catalog";
import { Alert } from "@/components/Alert/Alert";
import { toLocale } from "@/i18n/locale";
import { CourseView } from "./CourseView";

type Props = {
  params: Promise<{ locale: string; courseId: string }>;
};

// The title and the page need the same course, so it is requested once.
const loadCourse = cache(getCourse);

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, courseId } = await params;
  const t = await getTranslations({ locale: toLocale(locale), namespace: "CoursePage" });
  const { data } = await loadCourse(courseId);
  return { title: data?.title ?? t("title") };
}

// Course page (prototype, screen 1.3; FR-CAT-05).
export default async function CoursePage({ params }: Props) {
  const { courseId, locale: localeParam } = await params;
  const locale = toLocale(localeParam);
  setRequestLocale(locale);

  const [course, categories] = await Promise.all([loadCourse(courseId), getCategoryNames(locale)]);
  if (course.error) {
    if (course.error.code === "not_found") {
      notFound();
    }
    const t = await getTranslations("Errors");
    return (
      <div className="container">
        <Alert kind="error">{t(course.error.code === "network_error" ? "network_error" : "unknown")}</Alert>
      </div>
    );
  }
  return (
    <CourseView course={course.data} category={categories[course.data.category] ?? course.data.category} />
  );
}
