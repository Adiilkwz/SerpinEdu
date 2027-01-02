import type { Locale } from "next-intl";
import { api, type Schemas } from "./client";
import { send } from "./result";

export type CategoryNames = Record<string, string>;

// Names of the categories by slug, in the language of the interface.
export async function getCategoryNames(locale: Locale): Promise<CategoryNames> {
  const { data } = await send(api.GET("/categories"));
  return Object.fromEntries((data?.items ?? []).map(({ slug, name }) => [slug, name[locale]]));
}

export function getCourses(query: string, page: number, pageSize: number) {
  return send<Schemas["CoursePage"]>(
    api.GET("/courses", { params: { query: { q: query || undefined, page, page_size: pageSize } } }),
  );
}

export function getCourse(courseId: string) {
  return send<Schemas["CourseDetails"]>(
    api.GET("/courses/{course_id}", { params: { path: { course_id: courseId } } }),
  );
}
