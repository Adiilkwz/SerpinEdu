import { useEffect, useRef, useState, type FormEvent } from "react";
import type { ApiError, Result } from "@/api/result";

// Sends a form once at a time and moves the focus to the first wrong field.
export function useSubmit(action: (data: FormData) => Promise<Result<unknown>>) {
  const form = useRef<HTMLFormElement>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);

  useEffect(() => {
    form.current?.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus();
  }, [error]);

  async function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) {
      return;
    }
    setPending(true);
    const result = await action(new FormData(event.currentTarget));
    setError(result.error ?? null);
    setPending(false);
  }

  return { formProps: { ref: form, onSubmit, noValidate: true }, pending, error };
}
