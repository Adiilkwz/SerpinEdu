"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import type { Schemas } from "@/api/client";
import { send, type ApiError, type Result } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { Pagination } from "@/components/Pagination/Pagination";
import { ProgressBar } from "@/components/ProgressBar/ProgressBar";
import { Link, useRouter } from "@/i18n/navigation";
import { continueText, getMyCourse, lessonToContinue } from "@/learning/course";
import { userApi } from "@/session/session";
import { useUser } from "@/session/useUser";
import button from "@/components/Button/Button.module.css";
import styles from "./MyLearning.module.css";

const PAGE_SIZE = 12;

export function MyLearning({ page }: { page: number }) {
  const t = useTranslations("MyLearningPage");
  const user = useUser();

  return (
    <div className={`container ${styles.page}`}>
      <h1 className={styles.title}>{t("title")}</h1>
      {user && <MyCourses key={`${user.id} ${page}`} page={page} />}
    </div>
  );
}

function MyCourses({ page }: { page: number }) {
  const t = useTranslations("MyLearningPage");
  const errorText = useErrorText();
  const [result, setResult] = useState<Result<Schemas["MyEnrollmentPage"]> | null>(null);

  useEffect(() => {
    let current = true;
    const request = userApi.GET("/me/enrollments", { params: { query: { page, page_size: PAGE_SIZE } } });
    void send<Schemas["MyEnrollmentPage"]>(request).then((loaded) => {
      if (current) {
        setResult(loaded);
      }
    });
    return () => {
      current = false;
    };
  }, [page]);

  if (result === null) {
    return <p role="status">{t("loading")}</p>;
  }
  if (result.error) {
    return <Alert kind="error">{errorText.general(result.error)}</Alert>;
  }
  const { items, total } = result.data;
  if (total === 0) {
    return (
      <div className={styles.empty}>
        <p>{t("empty")}</p>
        <Link href="/courses" className={`${button.button} ${button.primary}`}>
          {t("toCatalog")}
        </Link>
      </div>
    );
  }
  return (
    <>
      <ul className={styles.grid}>
        {items.map((item) => (
          <CourseProgressCard key={item.course.id} {...item} />
        ))}
      </ul>
      <Pagination
        page={page}
        pages={Math.ceil(total / PAGE_SIZE)}
        href={(target) => ({ pathname: "/my-learning", query: target > 1 ? { page: target } : {} })}
      />
    </>
  );
}

function CourseProgressCard({ course, progress }: Schemas["MyEnrollment"]) {
  const t = useTranslations("Learning");
  const errorText = useErrorText();
  const router = useRouter();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function open() {
    setPending(true);
    const result = await getMyCourse(course.id);
    if (result.error) {
      setError(result.error);
      setPending(false);
      return;
    }
    const lessonId = lessonToContinue(result.data);
    router.push(lessonId ? `/lessons/${lessonId}` : `/courses/${course.id}`);
  }

  return (
    <li className={styles.card}>
      <h2 className={styles.cardTitle}>
        <Link href={`/courses/${course.id}`}>{course.title}</Link>
      </h2>
      <p className={styles.details}>{t("completed", progress)}</p>
      <ProgressBar percent={progress.percent} />
      {error && <Alert kind="error">{errorText.general(error)}</Alert>}
      <div className={styles.footer}>
        <span>{t("percent", progress)}</span>
        <button type="button" disabled={pending} onClick={open} className={`${button.button} ${button.primary}`}>
          {t(continueText(progress))}
          <span className="visually-hidden">: {course.title}</span>
        </button>
      </div>
    </li>
  );
}
