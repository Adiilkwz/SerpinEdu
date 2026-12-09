import { useTranslations, type Locale } from "next-intl";
import { getPathname } from "@/i18n/navigation";
import styles from "./SearchForm.module.css";

type Props = {
  // Unique id of the field, so that its label is linked to it.
  id: string;
  locale: Locale;
  defaultValue?: string;
  // "hero": on the blue block of the home page; "page": on a light page.
  variant?: "hero" | "page";
};

// Course search (FR-CAT-02): opens the catalog with the query in ?q=.
export function SearchForm({ id, locale, defaultValue, variant = "page" }: Props) {
  const t = useTranslations("Search");

  return (
    <form
      role="search"
      action={getPathname({ href: "/courses", locale })}
      className={variant === "hero" ? `${styles.form} ${styles.hero}` : styles.form}
    >
      <label htmlFor={id} className="visually-hidden">
        {t("label")}
      </label>
      <input
        id={id}
        name="q"
        type="search"
        defaultValue={defaultValue}
        placeholder={t("placeholder")}
        maxLength={100}
        className={styles.input}
      />
      <button type="submit" className={styles.button}>
        {t("submit")}
      </button>
    </form>
  );
}
