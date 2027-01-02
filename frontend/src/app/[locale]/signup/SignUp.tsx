"use client";

import { useLocale, useTranslations, type Locale } from "next-intl";
import { useState } from "react";
import { api } from "@/api/client";
import { send } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { AuthCard } from "@/components/AuthCard/AuthCard";
import { ConfirmEmailPanel } from "@/components/ConfirmEmailPanel/ConfirmEmailPanel";
import { SelectField, TextField } from "@/components/Field/Field";
import { useSubmit } from "@/components/Field/useSubmit";
import { useRouter } from "@/i18n/navigation";
import { routing } from "@/i18n/routing";
import { accountHref } from "@/session/next";
import { logIn } from "@/session/session";
import { useLeaveWhen } from "@/session/useLeaveWhen";
import { useSession } from "@/session/useSession";
import { timeZones, utcOffset } from "./timeZones";
import button from "@/components/Button/Button.module.css";
import styles from "@/components/AuthCard/AuthCard.module.css";

export function SignUp({ next }: { next?: string }) {
  const t = useTranslations("SignUpPage");
  const session = useSession();
  useLeaveWhen(session.status === "user" && session.user.email_confirmed, next ?? "/courses");

  if (session.status === "user" && !session.user.email_confirmed) {
    return <ConfirmEmailPanel email={session.user.email} />;
  }
  return (
    <AuthCard current="signup" title={t("heading")} next={next}>
      {session.status === "guest" && <SignUpForm next={next} />}
    </AuthCard>
  );
}

function SignUpForm({ next }: { next?: string }) {
  const t = useTranslations("SignUpPage");
  const fields = useTranslations("AccountFields");
  const languages = useTranslations("LocaleSwitcher");
  const errorText = useErrorText();
  const locale = useLocale();
  const router = useRouter();
  const [browserZone] = useState(() => Intl.DateTimeFormat().resolvedOptions().timeZone);
  const [zones] = useState(() => timeZones(browserZone).map((name) => ({ name, offset: utcOffset(name) })));

  const { formProps, pending, error } = useSubmit(async (data) => {
    const text = (name: string) => String(data.get(name));
    const registered = await send(
      api.POST("/auth/register", {
        body: {
          name: text("name"),
          email: text("email"),
          password: text("password"),
          interface_language: text("interface_language") as Locale,
          time_zone: text("time_zone"),
        },
      }),
    );
    if (registered.error) {
      return registered;
    }
    // Registration does not log in by itself. The account exists now, so if the login
    // fails, the user continues on the login page.
    const loggedIn = await logIn(text("email"), text("password"));
    if (loggedIn.error) {
      router.replace(accountHref("/login", next));
    }
    return { data: null };
  });

  return (
    <form {...formProps} className={styles.form}>
      {error && error.code !== "validation_error" && <Alert kind="error">{errorText.general(error)}</Alert>}
      <TextField label={fields("name")} name="name" autoComplete="name" error={errorText.field(error, "name")} />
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
        autoComplete="new-password"
        error={errorText.field(error, "password")}
      />
      <div className={styles.columns}>
        <SelectField
          label={fields("interfaceLanguage")}
          name="interface_language"
          defaultValue={locale}
          error={errorText.field(error, "interface_language")}
        >
          {routing.locales.map((value) => (
            <option key={value} value={value}>
              {languages(value)}
            </option>
          ))}
        </SelectField>
        <SelectField
          label={fields("timeZone")}
          name="time_zone"
          defaultValue={browserZone}
          error={errorText.field(error, "time_zone")}
        >
          {zones.map(({ name, offset }) => (
            <option key={name} value={name}>
              {`${name}, ${offset}`}
            </option>
          ))}
        </SelectField>
      </div>
      <p className={styles.hint}>{t("timeZoneHint")}</p>
      <button type="submit" disabled={pending} className={`${button.button} ${button.primary} ${button.wide}`}>
        {t("submit")}
      </button>
    </form>
  );
}
