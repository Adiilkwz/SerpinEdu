"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import type { Schemas } from "@/api/client";
import { send, type ApiError, type Result } from "@/api/result";
import { useErrorText } from "@/api/useErrorText";
import { Alert } from "@/components/Alert/Alert";
import { Markdown } from "@/components/Markdown/Markdown";
import { Link } from "@/i18n/navigation";
import { getMyCourse, type Course } from "@/learning/course";
import { playerUrl } from "@/learning/video";
import { userApi } from "@/session/session";
import { useUser } from "@/session/useUser";
import { CourseOutline } from "./CourseOutline";
import button from "@/components/Button/Button.module.css";
import styles from "./LessonView.module.css";

type Lesson = Schemas["Lesson"];

export function LessonView({ lessonId }: { lessonId: string }) {
  const user = useUser();
  return <div className="container">{user && <UserLesson key={user.id} userId={user.id} lessonId={lessonId} />}</div>;
}

// The course of the last opened lesson. The next lesson shows its outline at once instead of
// loading it again from an empty page.
let lastCourse: { userId: string; course: Course } | null = null;

function rememberedCourse(userId: string, lessonId: string): Course | null {
  const known =
    lastCourse?.userId === userId &&
    lastCourse.course.modules.some((module) => module.lessons.some((lesson) => lesson.id === lessonId));
  return known && lastCourse ? lastCourse.course : null;
}

function UserLesson({ userId, lessonId }: { userId: string; lessonId: string }) {
  const t = useTranslations("LessonPage");
  const [lesson, setLesson] = useState<Result<Lesson> | null>(null);
  const [course, setCourse] = useState(() => rememberedCourse(userId, lessonId));

  useEffect(() => {
    let current = true;

    async function load() {
      const path = { lesson_id: lessonId };
      const loaded = await send<Lesson>(userApi.GET("/lessons/{lesson_id}", { params: { path } }));
      if (!current) {
        return;
      }
      setLesson(loaded);
      if (loaded.error) {
        return;
      }
      // The author and the administrator can open a lesson of a course that is not
      // published; it has no course page, so the lesson is shown without the outline.
      const { data } = await getMyCourse(loaded.data.course_id);
      if (current && data) {
        setCourse(data);
      }
    }

    void load();
    return () => {
      current = false;
    };
  }, [lessonId]);

  useEffect(() => {
    if (course) {
      lastCourse = { userId, course };
    }
  }, [userId, course]);

  function onCompleted(progress: Schemas["CourseProgress"]) {
    if (lesson?.data) {
      setLesson({ data: { ...lesson.data, completed: true } });
    }
    if (course?.enrollment) {
      const ids = new Set([...course.enrollment.completed_lesson_ids, lessonId]);
      setCourse({ ...course, enrollment: { ...course.enrollment, progress, completed_lesson_ids: [...ids] } });
    }
  }

  if (lesson?.error) {
    return <LessonError error={lesson.error} />;
  }
  return (
    <div className={styles.columns}>
      {course ? <CourseOutline course={course} lessonId={lessonId} /> : <div />}
      <article className={styles.lesson} aria-labelledby="lesson-title">
        {lesson === null ? (
          <p role="status">{t("loading")}</p>
        ) : (
          <>
            <div>
              {course && <LessonPlace course={course} lesson={lesson.data} />}
              <h1 id="lesson-title" className={styles.title}>
                {lesson.data.title}
              </h1>
            </div>
            <LessonContent lesson={lesson.data} />
            <div className={styles.actions}>
              {course?.enrollment && lesson.data.type !== "test" && (
                <CompleteButton lesson={lesson.data} onCompleted={onCompleted} />
              )}
              <nav aria-label={t("lessons")} className={styles.links}>
                {lesson.data.previous_lesson && (
                  <Link
                    href={`/lessons/${lesson.data.previous_lesson.id}`}
                    title={lesson.data.previous_lesson.title}
                    className={button.button}
                  >
                    {t("previous")}
                  </Link>
                )}
                {lesson.data.next_lesson && (
                  <Link
                    href={`/lessons/${lesson.data.next_lesson.id}`}
                    title={lesson.data.next_lesson.title}
                    className={`${button.button} ${button.primary}`}
                  >
                    {t("next")}
                  </Link>
                )}
              </nav>
            </div>
          </>
        )}
      </article>
    </div>
  );
}

function LessonError({ error }: { error: ApiError }) {
  const t = useTranslations("LessonPage");
  const errorText = useErrorText();

  return (
    <div className={styles.errorActions}>
      <h1 className={styles.title}>{t("title")}</h1>
      <Alert kind="error">{errorText.general(error)}</Alert>
      <Link href="/courses" className={button.button}>
        {t("toCatalog")}
      </Link>
    </div>
  );
}

// "Module 1 · Lesson 2 · Video"
function LessonPlace({ course, lesson }: { course: Course; lesson: Lesson }) {
  const t = useTranslations("LessonPage");
  const moduleIndex = course.modules.findIndex((module) => module.id === lesson.module_id);
  const lessonIndex = course.modules[moduleIndex]?.lessons.findIndex(({ id }) => id === lesson.id) ?? -1;

  return lessonIndex === -1 ? null : (
    <p className={styles.place}>
      {t("place", { module: moduleIndex + 1, lesson: lessonIndex + 1, type: t(`types.${lesson.type}`) })}
    </p>
  );
}

function LessonContent({ lesson }: { lesson: Lesson }) {
  const t = useTranslations("LessonPage");

  if (lesson.type === "test") {
    return <p className={styles.text}>{t("testLater")}</p>;
  }
  if (lesson.type === "text") {
    return (
      <div className={styles.text}>
        <Markdown>{lesson.text_content ?? ""}</Markdown>
      </div>
    );
  }
  const player = playerUrl(lesson.video_url ?? "");
  if (player === null) {
    return (
      <p className={styles.text}>
        {t.rich("videoLink", {
          link: (text) => (
            <a href={lesson.video_url ?? undefined} target="_blank" rel="noopener noreferrer">
              {text}
            </a>
          ),
        })}
      </p>
    );
  }
  return (
    <iframe
      src={player}
      title={lesson.title}
      className={styles.video}
      allow="encrypted-media; fullscreen; picture-in-picture"
      allowFullScreen
      // YouTube refuses to play without the address of the site.
      referrerPolicy="strict-origin-when-cross-origin"
    />
  );
}

type CompleteButtonProps = {
  lesson: Lesson;
  onCompleted: (progress: Schemas["CourseProgress"]) => void;
};

// "Mark as completed" (FR-LRN-05).
function CompleteButton({ lesson, onCompleted }: CompleteButtonProps) {
  const t = useTranslations("LessonPage");
  const errorText = useErrorText();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  async function complete() {
    setPending(true);
    const path = { lesson_id: lesson.id };
    const result = await send<Schemas["LessonCompletion"]>(
      userApi.POST("/lessons/{lesson_id}/complete", { params: { path } }),
    );
    setError(result.error ?? null);
    setPending(false);
    if (!result.error) {
      onCompleted(result.data.course_progress);
    }
  }

  if (lesson.completed) {
    return <Alert kind="success">{t("completed")}</Alert>;
  }
  return (
    <>
      {error && <Alert kind="error">{errorText.general(error)}</Alert>}
      <button type="button" disabled={pending} onClick={complete} className={`${button.button} ${button.primary}`}>
        {t("complete")}
      </button>
    </>
  );
}
