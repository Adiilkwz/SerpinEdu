import type { ReactNode } from "react";
import styles from "./Alert.module.css";

type Props = {
  kind: "error" | "success";
  children: ReactNode;
};

export function Alert({ kind, children }: Props) {
  return (
    <p role={kind === "error" ? "alert" : "status"} className={`${styles.alert} ${styles[kind]}`}>
      {children}
    </p>
  );
}
