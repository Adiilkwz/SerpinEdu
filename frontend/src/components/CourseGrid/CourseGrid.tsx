import type { CategoryNames } from "@/api/catalog";
import type { Schemas } from "@/api/client";
import { CourseCard } from "@/components/CourseCard/CourseCard";
import styles from "./CourseGrid.module.css";

type Props = {
  courses: Schemas["CourseSummary"][];
  categories: CategoryNames;
};

export function CourseGrid({ courses, categories }: Props) {
  return (
    <ul className={styles.grid}>
      {courses.map((course) => (
        <li key={course.id} className={styles.item}>
          <CourseCard course={course} category={categories[course.category] ?? course.category} />
        </li>
      ))}
    </ul>
  );
}
