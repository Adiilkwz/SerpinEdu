import { useFormatter, useTranslations } from "next-intl";
import type { Schemas } from "@/api/client";

// "$19.99", or "Free" for a free course.
export function usePrice() {
  const t = useTranslations("Course");
  const format = useFormatter();

  return ({ amount, currency }: Schemas["Money"]) =>
    amount === 0 ? t("free") : format.number(amount / 100, { style: "currency", currency });
}
