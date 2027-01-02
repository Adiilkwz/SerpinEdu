import { useTranslations } from "next-intl";
import type { Schemas } from "@/api/client";
import { CourseCover } from "@/components/CourseCard/CourseCover";
import { usePrice } from "@/components/CourseCard/usePrice";
import { CourseRating } from "@/components/CourseRating/CourseRating";
import { Link } from "@/i18n/navigation";
import { EnrollPanel } from "./EnrollPanel";
import styles from "./CourseView.module.css";

type Props = {
  course: Schemas["CourseDetails"];
  category: string;
};

export function CourseView({ course, category }: Props) {
  const t = useTranslations("CoursePage");
  const common = useTranslations("Course");
  const price = usePrice();
  const lessons = course.modules.flatMap((module) => module.lessons);

  return (
    <>
      <section className={styles.hero} aria-labelledby="course-title">
        <div className={`container ${styles.columns}`}>
          <div className={styles.about}>
            <nav aria-label={t("path")} className={styles.path}>
              <Link href="/courses">{t("catalog")}</Link> / {category}
            </nav>
            <h1 id="course-title" className={styles.title}>
              {course.title}
            </h1>
            <p className={styles.description}>{course.description}</p>
            <ul className={styles.facts}>
              <li>
                <CourseRating rating={course.rating} />
              </li>
              <li>{t("students", { count: course.students_count })}</li>
              <li>{common(`levels.${course.level}`)}</li>
              <li>{common(`languages.${course.language}`)}</li>
              <li>{t("targetAudience", { audience: course.target_audience })}</li>
            </ul>
            <p className={styles.facts}>{t("author", { name: course.author.name })}</p>
          </div>
          <div className={styles.panel}>
            <div className={styles.cover}>
              <CourseCover url={course.cover_url} sizes="(max-width: 860px) 100vw, 300px" />
            </div>
            <p className={styles.price}>{price(course.price)}</p>
            <EnrollPanel courseId={course.id} free={course.price.amount === 0} />
            <p className={styles.content}>
              {[t("modules", { count: course.modules.length }), ...contentCounts(lessons)].join(" · ")}
            </p>
          </div>
        </div>
      </section>
      <section className={`container ${styles.syllabus}`} aria-labelledby="syllabus-title">
        <h2 id="syllabus-title" className={styles.heading}>
          {t("syllabus")}
        </h2>
        <ol className={styles.modules}>
          {course.modules.map((module, index) => (
            <li key={module.id} className={styles.module}>
              <div className={styles.moduleHeader}>
                <h3 className={styles.moduleTitle}>{t("module", { number: index + 1, title: module.title })}</h3>
                <span className={styles.count}>{contentCounts(module.lessons).join(" · ")}</span>
              </div>
              <ol className={styles.lessons}>
                {module.lessons.map((lesson) => (
                  <li key={lesson.id}>{lesson.title}</li>
                ))}
              </ol>
            </li>
          ))}
        </ol>
      </section>
    </>
  );

  // "3 lessons", "1 test"; a kind that the course does not have is left out.
  function contentCounts(items: Schemas["SyllabusLesson"][]): string[] {
    const tests = items.filter((lesson) => lesson.type === "test").length;
    const counts = { lessons: items.length - tests, tests };
    return (["lessons", "tests"] as const).filter((kind) => counts[kind] > 0).map((kind) => t(kind, { count: counts[kind] }));
  }
}
