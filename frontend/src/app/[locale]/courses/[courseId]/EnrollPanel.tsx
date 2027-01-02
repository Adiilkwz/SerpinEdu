"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import type { Schemas } from "@/api/client";
import { send, type ApiError, type Result } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { ProgressBar } from "@/components/ProgressBar/ProgressBar";
import { Link, useRouter } from "@/i18n/navigation";
import { continueText, getMyCourse, lessonToContinue, type Course } from "@/learning/course";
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

function UserPanel({ courseId, free, user }: Props & { user: Schemas["CurrentUser"] }) {
  const t = useTranslations("EnrollPanel");
  const learning = useTranslations("Learning");
  const errorText = useErrorText();
  const router = useRouter();
  const [loaded, setLoaded] = useState<Result<Course> | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    let current = true;
    void getMyCourse(courseId).then((result) => {
      if (current) {
        setLoaded(result);
      }
    });
    return () => {
      current = false;
    };
  }, [courseId]);

  async function enroll() {
    setPending(true);
    const result = await send(
      userApi.POST("/courses/{course_id}/enrollment", { params: { path: { course_id: courseId } } }),
    );
    if (result.error && result.error.code !== "already_enrolled") {
      setError(result.error);
    } else {
      setError(null);
      setLoaded(await getMyCourse(courseId));
      // The number of students on the page has changed.
      router.refresh();
    }
    setPending(false);
  }

  // The email may have been confirmed in another tab after the failed enrolment.
  const outdated = error?.code === "email_not_confirmed" && user.email_confirmed;
  const failed = loaded?.error ?? (outdated ? null : error);
  const course = loaded?.data;

  if (course?.enrollment) {
    const { progress } = course.enrollment;
    const lessonId = lessonToContinue(course);
    return (
      <div className={styles.panel}>
        <Alert kind="success">{t("enrolled")}</Alert>
        <p className={styles.text}>{t("progress", progress)}</p>
        <ProgressBar percent={progress.percent} />
        {lessonId && (
          <Link href={`/lessons/${lessonId}`} className={PRIMARY}>
            {learning(continueText(progress))}
          </Link>
        )}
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
