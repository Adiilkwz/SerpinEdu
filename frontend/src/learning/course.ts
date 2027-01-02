import type { Schemas } from "@/api/client";
import { send, type Result } from "@/api/result";
import { userApi } from "@/session/session";

export type Course = Schemas["CourseDetails"];

// The course page data for the current user: for an enrolled student with the progress.
export function getMyCourse(courseId: string): Promise<Result<Course>> {
  return send<Course>(userApi.GET("/courses/{course_id}", { params: { path: { course_id: courseId } } }));
}

// The lesson to go on with: the first one that is not completed, or the first lesson of a
// completed course.
export function lessonToContinue(course: Course): string | undefined {
  const lessons = course.modules.flatMap((module) => module.lessons);
  const completed = course.enrollment?.completed_lesson_ids ?? [];
  return (lessons.find((lesson) => !completed.includes(lesson.id)) ?? lessons[0])?.id;
}

// Key of the button text: "Start", "Continue" or "Review".
export function continueText({ completed, total }: Schemas["CourseProgress"]) {
  return completed === 0 ? "start" : completed < total ? "continue" : "review";
}
