"use client";

import { useTranslations } from "next-intl";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { AuthCard } from "@/components/AuthCard/AuthCard";
import { TextField } from "@/components/Field/Field";
import { useSubmit } from "@/components/Field/useSubmit";
import { hasLearning, logIn } from "@/session/session";
import { useLeaveWhen } from "@/session/useLeaveWhen";
import { useSession } from "@/session/useSession";
import button from "@/components/Button/Button.module.css";
import styles from "@/components/AuthCard/AuthCard.module.css";

export function LogIn({ next }: { next?: string }) {
  const t = useTranslations("LogInPage");
  const session = useSession();
  const home = session.status === "user" && hasLearning(session.user) ? "/my-learning" : "/courses";
  useLeaveWhen(session.status === "user", next ?? home);

  return (
    <AuthCard current="login" title={t("heading")} next={next}>
      {session.status === "guest" && <LogInForm />}
    </AuthCard>
  );
}

function LogInForm() {
  const t = useTranslations("LogInPage");
  const fields = useTranslations("AccountFields");
  const errorText = useErrorText();
  const { formProps, pending, error } = useSubmit((data) =>
    logIn(String(data.get("email")), String(data.get("password"))),
  );

  return (
    <form {...formProps} className={styles.form}>
      {error && error.code !== "validation_error" && <Alert kind="error">{errorText.general(error)}</Alert>}
      <TextField
        label={fields("email")}
        name="email"
        type="email"
        autoComplete="username"
        error={errorText.field(error, "email")}
      />
      <TextField
        label={fields("password")}
        name="password"
        type="password"
        autoComplete="current-password"
        error={errorText.field(error, "password")}
      />
      <button type="submit" disabled={pending} className={`${button.button} ${button.primary} ${button.wide}`}>
        {t("submit")}
      </button>
    </form>
  );
}
