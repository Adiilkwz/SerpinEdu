import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import { Link } from "@/i18n/navigation";
import { accountHref } from "@/session/next";
import styles from "./AuthCard.module.css";

type Props = {
  current: "signup" | "login";
  title: string;
  next?: string;
  children: ReactNode;
};

// Card with the tabs "Sign up" and "Log in" (prototype, screen 2.1).
export function AuthCard({ current, title, next, children }: Props) {
  const t = useTranslations("Header");

  function tab(page: Props["current"], text: string) {
    const isCurrent = page === current;
    return (
      <Link
        href={accountHref(`/${page}`, next)}
        aria-current={isCurrent ? "page" : undefined}
        className={isCurrent ? `${styles.tab} ${styles.currentTab}` : styles.tab}
      >
        {text}
      </Link>
    );
  }

  return (
    <div className="container">
      <section className={styles.card} aria-labelledby="page-title">
        <nav className={styles.tabs} aria-label={t("account")}>
          {tab("signup", t("signUp"))}
          {tab("login", t("logIn"))}
        </nav>
        <h1 id="page-title" className={styles.title}>
          {title}
        </h1>
        {children}
      </section>
    </div>
  );
}
