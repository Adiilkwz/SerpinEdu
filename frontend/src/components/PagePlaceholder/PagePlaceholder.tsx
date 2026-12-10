import { useTranslations } from "next-intl";
import type { ReactNode } from "react";
import styles from "./PagePlaceholder.module.css";

type Props = {
  title: string;
  text: string;
  children?: ReactNode;
};

// Placeholder of a page that is not built yet: its title and what the page will contain.
export function PagePlaceholder({ title, text, children }: Props) {
  const t = useTranslations("Placeholder");

  return (
    <div className="container">
      <section className={styles.card} aria-labelledby="page-title">
        <span className={styles.badge}>{t("badge")}</span>
        <h1 id="page-title" className={styles.title}>
          {title}
        </h1>
        {children}
        <p className={styles.text}>{text}</p>
      </section>
    </div>
  );
}
