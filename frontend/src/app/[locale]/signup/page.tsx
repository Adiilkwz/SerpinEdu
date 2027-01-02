import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { toLocale } from "@/i18n/locale";
import { nextPath } from "@/session/next";
import { SignUp } from "./SignUp";

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "SignUpPage" });
  return { title: t("title") };
}

// Sign-up page (prototype, screen 2.1; FR-ACC-01, FR-ACC-06).
export default async function SignUpPage({ params, searchParams }: Props) {
  setRequestLocale(toLocale((await params).locale));
  return <SignUp next={nextPath((await searchParams).next)} />;
}
