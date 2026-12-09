import { notFound } from "next/navigation";

// Any path inside a language that has no page (e.g. /en/unknown) shows the translated 404 page.
export default function CatchAllPage() {
  notFound();
}
