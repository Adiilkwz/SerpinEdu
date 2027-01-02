import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { toLocale } from "@/i18n/locale";
import { nextPath } from "@/session/next";
import { LogIn } from "./LogIn";

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "LogInPage" });
  return { title: t("title") };
}

// Login page (FR-ACC-03).
export default async function LogInPage({ params, searchParams }: Props) {
  setRequestLocale(toLocale((await params).locale));
  return <LogIn next={nextPath((await searchParams).next)} />;
}
