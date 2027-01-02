import { useId, type ComponentProps } from "react";
import styles from "./Field.module.css";

type Common = {
  label: string;
  error?: string;
};

export function TextField({ label, error, ...input }: Common & ComponentProps<"input">) {
  const id = useId();
  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <input id={id} className={styles.control} {...errorProps(id, error)} {...input} />
      <FieldError id={id} error={error} />
    </div>
  );
}

export function SelectField({ label, error, ...select }: Common & ComponentProps<"select">) {
  const id = useId();
  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <select id={id} className={styles.control} {...errorProps(id, error)} {...select} />
      <FieldError id={id} error={error} />
    </div>
  );
}

function errorProps(id: string, error?: string) {
  return error === undefined ? {} : { "aria-invalid": true, "aria-describedby": `${id}-error` };
}

function FieldError({ id, error }: { id: string; error?: string }) {
  return error === undefined ? null : (
    <p id={`${id}-error`} className={styles.error}>
      {error}
    </p>
  );
}
