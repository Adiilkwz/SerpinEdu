import { useTranslations } from "next-intl";
import type { ApiError } from "./result";

// Texts of API errors in the language of the interface.
export function useErrorText() {
  const t = useTranslations("Errors");
  type Key = Parameters<typeof t>[0];

  function text(key: string, fallback: Key) {
    return t.has(key as Key) ? t(key as Key) : t(fallback);
  }

  return {
    general: (error: ApiError) => text(error.code, "unknown"),
    field: (error: ApiError | null, name: string) => {
      const code = error?.fields[name];
      return code === undefined ? undefined : text(`fields.${name}.${code}`, "fields.invalid");
    },
  };
}
