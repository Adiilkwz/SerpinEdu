import Image from "next/image";
import styles from "./CourseCard.module.css";

// Cover of a course, or a plain background if it has none. The browser loads the picture
// from the object storage itself: the web server may not have access to its public address.
export function CourseCover({ url, sizes }: { url: string | null; sizes: string }) {
  return url === null ? null : <Image src={url} alt="" fill sizes={sizes} unoptimized className={styles.picture} />;
}
