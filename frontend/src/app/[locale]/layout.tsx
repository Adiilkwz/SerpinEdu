import type { Metadata } from "next";
import { Manrope } from "next/font/google";
import { notFound } from "next/navigation";
import { hasLocale, NextIntlClientProvider } from "next-intl";
import { getMessages, getTranslations, setRequestLocale } from "next-intl/server";
import type { ReactNode } from "react";
import { Footer } from "@/components/Footer/Footer";
import { Header } from "@/components/Header/Header";
import { routing } from "@/i18n/routing";
import { SessionStarter } from "@/session/SessionStarter";
import "../globals.css";

// Manrope has Latin and Cyrillic letters, so English and Russian use one font (FR-UI-01).
// next/font downloads the font at build time and serves it from the application itself.
const manrope = Manrope({
  subsets: ["latin", "cyrillic"],
  variable: "--font-manrope",
  display: "swap",
});

type Props = {
  children: ReactNode;
  params: Promise<{ locale: string }>;
};

// Pages are prerendered for both languages.
export function generateStaticParams() {
  return routing.locales.map((locale) => ({ locale }));
}

export async function generateMetadata({ params }: Omit<Props, "children">): Promise<Metadata> {
  const { locale } = await params;
  if (!hasLocale(routing.locales, locale)) {
    return {};
  }
  const t = await getTranslations({ locale, namespace: "Metadata" });
  return {
    title: { default: t("title"), template: `%s | ${t("title")}` },
    description: t("description"),
  };
}

// Root layout of every page. The language comes from the first part of the path.
export default async function LocaleLayout({ children, params }: Props) {
  const { locale } = await params;
  if (!hasLocale(routing.locales, locale)) {
    notFound();
  }
  setRequestLocale(locale);
  const messages = await getMessages();
  const t = await getTranslations({ locale, namespace: "Common" });

  return (
    <html lang={locale} className={manrope.variable}>
      <body>
        <NextIntlClientProvider locale={locale} messages={messages}>
          {/* Lets keyboard users skip the header (NFR-USE-03). */}
          <a href="#main" className="skip-link">
            {t("skipToContent")}
          </a>
          <SessionStarter />
          <Header />
          <main id="main" className="page">
            {children}
          </main>
          <Footer />
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
