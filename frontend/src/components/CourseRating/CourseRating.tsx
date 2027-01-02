import { useFormatter, useTranslations } from "next-intl";
import type { Schemas } from "@/api/client";
import styles from "./CourseRating.module.css";

// Average rating with the number of ratings, e.g. "★ 4.7 (128)".
export function CourseRating({ rating }: { rating: Schemas["Rating"] }) {
  const t = useTranslations("Course");
  const format = useFormatter();

  if (rating.average === null) {
    return <span className={styles.none}>{t("noRatings")}</span>;
  }
  const average = format.number(rating.average, { minimumFractionDigits: 1, maximumFractionDigits: 1 });
  return (
    <span className={styles.rating}>
      <svg className={styles.star} width="14" height="14" viewBox="0 0 24 24" aria-hidden="true">
        <path fill="currentColor" d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21 7 14.2 2 9.3l6.9-1z" />
      </svg>
      <span aria-hidden="true">{`${average} (${rating.count})`}</span>
      <span className="visually-hidden">{t("rating", { average, count: rating.count })}</span>
    </span>
  );
}
