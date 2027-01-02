import { useTranslations } from "next-intl";
import { ProgressBar } from "@/components/ProgressBar/ProgressBar";
import { Link } from "@/i18n/navigation";
import type { Course } from "@/learning/course";
import styles from "./CourseOutline.module.css";

type Props = {
  course: Course;
  lessonId: string;
};

// Modules and lessons of the course with the completed ones marked, and the progress. The
// module of the open lesson is unfolded.
export function CourseOutline({ course, lessonId }: Props) {
  const t = useTranslations("LessonPage");
  const common = useTranslations("Learning");
  const coursePage = useTranslations("CoursePage");
  const completed = new Set(course.enrollment?.completed_lesson_ids);

  return (
    <nav aria-label={t("outline")} className={styles.outline}>
      <p className={styles.course}>
        <Link href={`/courses/${course.id}`}>{course.title}</Link>
      </p>
      {course.enrollment && (
        <div>
          <p className={styles.progress}>
            {common("completed", course.enrollment.progress)} · {course.enrollment.progress.percent}%
          </p>
          <ProgressBar percent={course.enrollment.progress.percent} />
        </div>
      )}
      {course.modules.map((module, index) => (
        <details key={module.id} open={module.lessons.some(({ id }) => id === lessonId)}>
          <summary className={styles.module}>
            {coursePage("module", { number: index + 1, title: module.title })}
          </summary>
          <ol className={styles.lessons}>
            {module.lessons.map((lesson) => (
              <li key={lesson.id}>
                <Link
                  href={`/lessons/${lesson.id}`}
                  aria-current={lesson.id === lessonId ? "page" : undefined}
                  className={lesson.id === lessonId ? `${styles.lesson} ${styles.current}` : styles.lesson}
                >
                  <span className={styles.mark}>{completed.has(lesson.id) && <CheckMark label={t("completed")} />}</span>
                  {lesson.title}
                </Link>
              </li>
            ))}
          </ol>
        </details>
      ))}
    </nav>
  );
}

function CheckMark({ label }: { label: string }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" role="img" aria-label={label}>
      <path
        d="m4 12 6 6L20 6"
        fill="none"
        stroke="currentColor"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
