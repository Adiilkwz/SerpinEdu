"use client";

import { useTranslations } from "next-intl";
import { hasLearning } from "@/session/session";
import { useSession } from "@/session/useSession";
import { NavLink } from "./NavLink";

export function MyLearningLink() {
  const t = useTranslations("Header");
  const session = useSession();

  return session.status === "user" && hasLearning(session.user) ? (
    <NavLink href="/my-learning" also="/lessons">
      {t("myLearning")}
    </NavLink>
  ) : null;
}
