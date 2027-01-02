import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { toLocale } from "@/i18n/locale";
import { ConfirmEmail } from "./ConfirmEmail";

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "ConfirmEmailPage" });
  return { title: t("title") };
}

// Page of the link in the confirmation email (FR-ACC-02).
export default async function ConfirmEmailPage({ params, searchParams }: Props) {
  setRequestLocale(toLocale((await params).locale));
  const { token } = await searchParams;
  return <ConfirmEmail token={typeof token === "string" ? token : ""} />;
}
