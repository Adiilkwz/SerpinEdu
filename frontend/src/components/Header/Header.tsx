import { useTranslations } from "next-intl";
import { Link } from "@/i18n/navigation";
import { LocaleSwitcher } from "@/components/LocaleSwitcher/LocaleSwitcher";
import { NavLink } from "./NavLink";
import styles from "./Header.module.css";

// Header of every page for a guest, as in the prototype (screens 1.1–1.3, 2.1).
// The header of a logged-in user (streak, level, XP, avatar) is added with authentication.
export function Header() {
  const t = useTranslations("Header");
  const common = useTranslations("Common");

  return (
    <header className={styles.header}>
      <div className={`container ${styles.inner}`}>
        <Link href="/" className={styles.logo} aria-label={t("homeLink")}>
          {common("brand")}
        </Link>
        <nav aria-label={t("mainNavigation")} className={styles.nav}>
          <NavLink href="/courses">{t("catalog")}</NavLink>
        </nav>
        <div className={styles.spacer} />
        <LocaleSwitcher />
        <Link href="/login" className={`${styles.button} ${styles.buttonOutline}`}>
          {t("logIn")}
        </Link>
        <Link href="/signup" className={`${styles.button} ${styles.buttonPrimary}`}>
          {t("signUp")}
        </Link>
      </div>
    </header>
  );
}
