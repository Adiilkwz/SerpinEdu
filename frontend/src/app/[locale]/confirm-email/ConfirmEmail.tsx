"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import type { Result } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { ConfirmEmailPanel } from "@/components/ConfirmEmailPanel/ConfirmEmailPanel";
import { Link } from "@/i18n/navigation";
import { confirmEmail } from "@/session/session";
import { useSession } from "@/session/useSession";
import button from "@/components/Button/Button.module.css";
import styles from "@/components/AuthCard/AuthCard.module.css";

export function ConfirmEmail({ token }: { token: string }) {
  const t = useTranslations("ConfirmEmailPage");
  const errorText = useErrorText();
  const session = useSession();
  const [result, setResult] = useState<Result<unknown> | null>(null);
  const sent = useRef(false);
  const ready = session.status !== "loading";

  async function confirm() {
    setResult(null);
    setResult(await confirmEmail(token));
  }

  useEffect(() => {
    // The token works once, so it is sent once even if React runs the effect again.
    if (ready && token !== "" && !sent.current) {
      sent.current = true;
      void confirmEmail(token).then(setResult);
    }
  }, [ready, token]);

  const error = result?.error;
  const confirmed = (result !== null && !error) || (session.status === "user" && session.user.email_confirmed);

  if (!confirmed && session.status === "user" && (token === "" || error?.code === "invalid_or_expired_token")) {
    return (
      <ConfirmEmailPanel email={session.user.email}>
        {error && <Alert kind="error">{errorText.general(error)}</Alert>}
      </ConfirmEmailPanel>
    );
  }

  const primary = `${button.button} ${button.primary} ${button.wide}`;
  const logInLink = (
    <Link href={{ pathname: "/login", query: confirmed ? {} : { next: "/confirm-email" } }} className={primary}>
      {t("logIn")}
    </Link>
  );

  return (
    <div className="container">
      <section className={styles.card} aria-labelledby="page-title" aria-live="polite">
        <h1 id="page-title" className={styles.title}>
          {confirmed ? t("confirmedTitle") : t("title")}
        </h1>
        {confirmed ? (
          <>
            <p className={styles.text}>{t("confirmedText")}</p>
            {session.status === "user" ? (
              <Link href="/courses" className={primary}>
                {t("toCatalog")}
              </Link>
            ) : (
              logInLink
            )}
          </>
        ) : error ? (
          <>
            <Alert kind="error">{errorText.general(error)}</Alert>
            {error.code === "invalid_or_expired_token" ? (
              <>
                <p className={styles.text}>{t("logInForNewLink")}</p>
                {logInLink}
              </>
            ) : (
              <button type="button" onClick={confirm} className={primary}>
                {t("tryAgain")}
              </button>
            )}
          </>
        ) : ready && token === "" ? (
          <>
            <p className={styles.text}>{t("noToken")}</p>
            {logInLink}
          </>
        ) : (
          <p className={styles.text}>{t("checking")}</p>
        )}
      </section>
    </div>
  );
}
