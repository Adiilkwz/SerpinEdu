import { useTranslations } from "next-intl";
import type { Schemas } from "@/api/client";
import { CourseRating } from "@/components/CourseRating/CourseRating";
import { Link } from "@/i18n/navigation";
import { CourseCover } from "./CourseCover";
import { usePrice } from "./usePrice";
import styles from "./CourseCard.module.css";

type Props = {
  course: Schemas["CourseSummary"];
  category: string;
};

// Course in the catalog and on the home page (prototype, screens 1.1 and 1.2).
export function CourseCard({ course, category }: Props) {
  const t = useTranslations("Course");
  const price = usePrice();

  return (
    <article className={styles.card}>
      <div className={styles.cover}>
        <CourseCover url={course.cover_url} sizes="(max-width: 640px) 100vw, 300px" />
        <span className={styles.category}>{category}</span>
      </div>
      <div className={styles.body}>
        <h3 className={styles.title}>
          <Link href={`/courses/${course.id}`} className={styles.link}>
            {course.title}
          </Link>
        </h3>
        <p className={styles.details}>
          {[course.author.name, t(`levels.${course.level}`), t(`languages.${course.language}`)].join(" · ")}
        </p>
        <div className={styles.footer}>
          <CourseRating rating={course.rating} />
          <span className={styles.price}>{price(course.price)}</span>
        </div>
      </div>
    </article>
  );
}
