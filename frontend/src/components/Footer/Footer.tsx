import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import styles from "./Footer.module.css";

// Footer of every page, as in the prototype.
export function Footer() {
  const t = useTranslations("Footer");
  const common = useTranslations("Common");

  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.inner}`}>
        <span className={styles.brand}>{common("brand")}</span>
        <Link href="/courses" className={styles.link}>
          {t("catalog")}
        </Link>
        <span>{t("diplomaProject")}</span>
      </div>
    </footer>
  );
}
