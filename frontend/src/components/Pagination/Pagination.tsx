import { useTranslations } from "next-intl";
import type { ComponentProps } from "react";
import { Link } from "@/i18n/navigation";
import button from "@/components/Button/Button.module.css";
import styles from "./Pagination.module.css";

type Props = {
  page: number;
  pages: number;
  href: (page: number) => ComponentProps<typeof Link>["href"];
};

export function Pagination({ page, pages, href }: Props) {
  const t = useTranslations("Pagination");

  if (pages <= 1) {
    return null;
  }
  return (
    <nav aria-label={t("label")} className={styles.pages}>
      {page > 1 && (
        <Link href={href(page - 1)} rel="prev" className={button.button}>
          {t("previous")}
        </Link>
      )}
      <span>{t("current", { page, pages })}</span>
      {page < pages && (
        <Link href={href(page + 1)} rel="next" className={button.button}>
          {t("next")}
        </Link>
      )}
    </nav>
  );
}
