import { useEffect } from "react";
import { useRouter } from "@/i18n/navigation";

// Opens another page as soon as the condition is true, e.g. after the login.
export function useLeaveWhen(condition: boolean, path: string) {
  const router = useRouter();

  useEffect(() => {
    if (condition) {
      router.replace(path);
    }
  }, [condition, path, router]);
}
