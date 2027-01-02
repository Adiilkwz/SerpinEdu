import { useTranslations } from "next-intl";
import { Suspense } from "react";
import { Link } from "@/i18n/navigation";
import { LocaleSwitcher } from "@/components/LocaleSwitcher/LocaleSwitcher";
import { AccountMenu } from "./AccountMenu";
import { MyLearningLink } from "./MyLearningLink";
import { NavLink } from "./NavLink";
import styles from "./Header.module.css";

// Header of every page, as in the prototype. The streak, the level and the XP are added
// with the profile page.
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
          <MyLearningLink />
        </nav>
        <div className={styles.spacer} />
        <LocaleSwitcher />
        <div className={styles.account}>
          <Suspense>
            <AccountMenu />
          </Suspense>
        </div>
      </div>
    </header>
  );
}
