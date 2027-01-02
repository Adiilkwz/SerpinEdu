"use client";

import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { useState } from "react";
import { Link, usePathname } from "@/i18n/navigation";
import { accountHref } from "@/session/next";
import { logOut } from "@/session/session";
import { useSession } from "@/session/useSession";
import button from "@/components/Button/Button.module.css";
import styles from "./Header.module.css";

// "Log in" and "Sign up" for a guest, the initials and "Log out" for a user.
export function AccountMenu() {
  const t = useTranslations("Header");
  const session = useSession();
  const pathname = usePathname();
  const query = useSearchParams().toString();
  const [pending, setPending] = useState(false);
  const [failed, setFailed] = useState(false);

  async function onLogOut() {
    setPending(true);
    setFailed(Boolean((await logOut()).error));
    setPending(false);
  }

  if (session.status === "user") {
    return (
      <>
        {failed && (
          <span role="alert" className={styles.error}>
            {t("logOutFailed")}
          </span>
        )}
        <span role="img" aria-label={session.user.name} title={session.user.name} className={styles.avatar}>
          {initials(session.user.name)}
        </span>
        <button type="button" disabled={pending} onClick={onLogOut} className={button.button}>
          {t("logOut")}
        </button>
      </>
    );
  }
  if (session.status === "loading" || pathname === "/login" || pathname === "/signup") {
    return null;
  }
  const here = query === "" ? pathname : `${pathname}?${query}`;
  return (
    <>
      <Link href={accountHref("/login", here)} className={button.button}>
        {t("logIn")}
      </Link>
      <Link href={accountHref("/signup", here)} className={`${button.button} ${button.primary}`}>
        {t("signUp")}
      </Link>
    </>
  );
}

// "Yerassyl Kuanyshov" → "YK"
function initials(name: string): string {
  const words = name.split(/\s+/).filter(Boolean);
  const letters = words.length > 1 ? [words[0], words[words.length - 1]] : words;
  return letters.map((word) => [...word][0].toUpperCase()).join("");
}
