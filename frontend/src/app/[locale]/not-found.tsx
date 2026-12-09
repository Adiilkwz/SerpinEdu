import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import styles from "./not-found.module.css";

// Page shown for an unknown path, in the language of the path (e.g. /ru/unknown).
export default function NotFoundPage() {
  const t = useTranslations("NotFoundPage");

  return (
    <div className={`container ${styles.notFound}`}>
      <p className={styles.code}>404</p>
      <h1 className={styles.title}>{t("title")}</h1>
      <p className={styles.text}>{t("text")}</p>
      <Link href="/" className={styles.link}>
        {t("homeLink")}
      </Link>
    </div>
  );
}
