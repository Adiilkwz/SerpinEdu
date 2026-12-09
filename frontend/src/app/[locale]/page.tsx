import type { Locale } from "next-intl";
import { useTranslations } from "next-intl";
import { setRequestLocale } from "next-intl/server";
import { use } from "react";

type Props = {
  params: Promise<{ locale: string }>;
};

// Home page. The full page with search and course collections comes later in DIP-30.
export default function HomePage({ params }: Props) {
  const { locale } = use(params);
  // The layout has already checked that the language is "en" or "ru".
  setRequestLocale(locale as Locale);
  const t = useTranslations("HomePage");

  return (
    <div className="container">
      <h1>{t("title")}</h1>
      <p>{t("subtitle")}</p>
    </div>
  );
}
