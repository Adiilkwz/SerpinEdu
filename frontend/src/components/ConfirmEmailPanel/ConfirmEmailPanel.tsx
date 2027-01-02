"use client";

import { useTranslations } from "next-intl";
import { useState, type ReactNode } from "react";
import { send, type ApiError } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { loadUser, userApi } from "@/session/session";
import button from "@/components/Button/Button.module.css";
import styles from "@/components/AuthCard/AuthCard.module.css";

type Props = {
  email: string;
  children?: ReactNode;
};

type Message = { kind: "error"; error: ApiError } | { kind: "sent" } | { kind: "notConfirmed" };

// "Confirm your email" for a logged-in user (prototype, screen 2.1; FR-ACC-02). When the
// email is confirmed, the session changes and the page that shows the panel goes on.
export function ConfirmEmailPanel({ email, children }: Props) {
  const t = useTranslations("ConfirmEmailPanel");
  const errorText = useErrorText();
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState<Message | null>(null);

  async function run(action: () => Promise<Message>) {
    setPending(true);
    setMessage(await action());
    setPending(false);
  }

  async function check(): Promise<Message> {
    const result = await loadUser();
    return result.error ? { kind: "error", error: result.error } : { kind: "notConfirmed" };
  }

  async function sendAgain(): Promise<Message> {
    const result = await send(userApi.POST("/auth/confirm-email/resend"));
    if (!result.error) {
      return { kind: "sent" };
    }
    return result.error.code === "email_already_confirmed" ? check() : { kind: "error", error: result.error };
  }

  return (
    <div className="container">
      <section className={styles.card} aria-labelledby="page-title">
        <svg className={styles.icon} width="38" height="38" viewBox="0 0 24 24" aria-hidden="true">
          <g fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
            <rect x="2" y="4" width="20" height="16" rx="2" />
            <path d="m3 7 9 6 9-6" />
          </g>
        </svg>
        <h1 id="page-title" className={styles.title}>
          {t("title")}
        </h1>
        {children}
        <p className={styles.text}>{t.rich("text", { email, b: (chunks) => <strong>{chunks}</strong> })}</p>
        {message?.kind === "error" && <Alert kind="error">{errorText.general(message.error)}</Alert>}
        {message?.kind === "notConfirmed" && <Alert kind="error">{t("notConfirmed")}</Alert>}
        {message?.kind === "sent" && <Alert kind="success">{t("sent")}</Alert>}
        <div className={styles.actions}>
          <button
            type="button"
            disabled={pending}
            onClick={() => run(check)}
            className={`${button.button} ${button.wide}`}
          >
            {t("continue")}
          </button>
          <button type="button" disabled={pending} onClick={() => run(sendAgain)} className={button.link}>
            {t("sendAgain")}
          </button>
        </div>
      </section>
    </div>
  );
}
