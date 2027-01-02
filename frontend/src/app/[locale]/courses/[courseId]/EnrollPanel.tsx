"use client";

import { useTranslations } from "next-intl";
import { useCallback, useEffect, useState } from "react";
import type { Schemas } from "@/api/client";
import { send, type ApiError, type Result } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { Link, useRouter } from "@/i18n/navigation";
import { accountHref } from "@/session/next";
import { userApi } from "@/session/session";
import { useSession } from "@/session/useSession";
import button from "@/components/Button/Button.module.css";
import styles from "./EnrollPanel.module.css";

const PRIMARY = `${button.button} ${button.primary} ${button.wide}`;

type Props = {
  courseId: string;
  free: boolean;
};

// Enrolment in a free course with one action (FR-LRN-01) and the progress of an enrolled
// student (FR-LRN-07).
export function EnrollPanel({ courseId, free }: Props) {
  const t = useTranslations("EnrollPanel");
  const session = useSession();

  if (session.status === "user") {
    return <UserPanel key={session.user.id} courseId={courseId} free={free} user={session.user} />;
  }
  if (!free) {
    return <p className={styles.text}>{t("paymentLater")}</p>;
  }
  if (session.status === "loading") {
    return <EnrollButton disabled />;
  }
  return (
    <Link href={accountHref("/signup", `/courses/${courseId}`)} className={PRIMARY}>
      {t("enroll")}
    </Link>
  );
}

type Enrollment = Schemas["CourseDetails"]["enrollment"];

function UserPanel({ courseId, free, user }: Props & { user: Schemas["CurrentUser"] }) {
  const t = useTranslations("EnrollPanel");
  const errorText = useErrorText();
  const router = useRouter();
  const [loaded, setLoaded] = useState<Result<Enrollment> | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  const load = useCallback(async (): Promise<Result<Enrollment>> => {
    const course = await send(userApi.GET("/courses/{course_id}", { params: { path: { course_id: courseId } } }));
    return course.error ? course : { data: course.data.enrollment };
  }, [courseId]);

  useEffect(() => {
    let current = true;
    void load().then((result) => {
      if (current) {
        setLoaded(result);
      }
    });
    return () => {
      current = false;
    };
  }, [load]);

  async function enroll() {
    setPending(true);
    const result = await send(
      userApi.POST("/courses/{course_id}/enrollment", { params: { path: { course_id: courseId } } }),
    );
    if (result.error && result.error.code !== "already_enrolled") {
      setError(result.error);
    } else {
      setError(null);
      setLoaded(await load());
      // The number of students on the page has changed.
      router.refresh();
    }
    setPending(false);
  }

  // The email may have been confirmed in another tab after the failed enrolment.
  const outdated = error?.code === "email_not_confirmed" && user.email_confirmed;
  const failed = loaded?.error ?? (outdated ? null : error);
  const enrollment = loaded?.data;

  if (enrollment) {
    const { completed, total, percent } = enrollment.progress;
    return (
      <div className={styles.panel}>
        <Alert kind="success">{t("enrolled")}</Alert>
        <p className={styles.text}>{t("progress", { completed, total, percent })}</p>
        <progress className={styles.bar} value={percent} max={100} aria-label={t("progressLabel")} />
      </div>
    );
  }
  if (!free) {
    return <p className={styles.text}>{t("paymentLater")}</p>;
  }
  if (user.role === "administrator") {
    return <p className={styles.text}>{t("administrator")}</p>;
  }
  return (
    <div className={styles.panel}>
      {failed && <Alert kind="error">{errorText.general(failed)}</Alert>}
      {failed?.code === "email_not_confirmed" ? (
        <Link href="/confirm-email" className={PRIMARY}>
          {t("confirmEmail")}
        </Link>
      ) : (
        <EnrollButton disabled={loaded === null || pending} onClick={enroll} />
      )}
    </div>
  );
}

function EnrollButton(props: { disabled: boolean; onClick?: () => void }) {
  const t = useTranslations("EnrollPanel");
  return (
    <button type="button" className={PRIMARY} {...props}>
      {t("enroll")}
    </button>
  );
}
