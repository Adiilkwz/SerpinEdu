import type { Metadata } from "next";
import { useTranslations } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { use } from "react";
import { PagePlaceholder } from "@/components/PagePlaceholder/PagePlaceholder";
import { toLocale } from "@/i18n/locale";

type Props = {
  params: Promise<{ locale: string }>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "ProfilePage" });
  return { title: t("title") };
}

// Profile page (prototype, screen 4.1; FR-ACC-07). The data comes from GET /me/profile later.
export default function ProfilePage({ params }: Props) {
  const locale = toLocale(use(params).locale);
  setRequestLocale(locale);
  const t = useTranslations("ProfilePage");

  return <PagePlaceholder title={t("title")} text={t("text")} />;
}
