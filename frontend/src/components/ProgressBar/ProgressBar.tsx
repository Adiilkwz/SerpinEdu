import { useTranslations } from "next-intl";
import styles from "./ProgressBar.module.css";

export function ProgressBar({ percent }: { percent: number }) {
  const t = useTranslations("Learning");
  return <progress className={styles.bar} value={percent} max={100} aria-label={t("progressLabel")} />;
}
