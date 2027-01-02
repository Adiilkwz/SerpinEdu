import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { toLocale } from "@/i18n/locale";
import { MyLearning } from "./MyLearning";

type Props = {
  params: Promise<{ locale: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
};

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const locale = toLocale((await params).locale);
  const t = await getTranslations({ locale, namespace: "MyLearningPage" });
  return { title: t("title") };
}

// My learning (prototype, screen 2.3; FR-LRN-12). Certificates and purchases are added later.
export default async function MyLearningPage({ params, searchParams }: Props) {
  setRequestLocale(toLocale((await params).locale));
  const page = Number((await searchParams).page);
  return <MyLearning page={Number.isInteger(page) && page >= 1 && page <= 100_000 ? page : 1} />;
}
