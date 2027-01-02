import { usePathname } from "@/i18n/navigation";
import type { User } from "./session";
import { useLeaveWhen } from "./useLeaveWhen";
import { useSession } from "./useSession";

// The user of a page that needs a login. A guest is sent to the login page and comes back
// after it; until the session is known, the result is null.
export function useUser(): User | null {
  const session = useSession();
  const pathname = usePathname();
  useLeaveWhen(session.status === "guest", `/login?next=${encodeURIComponent(pathname)}`);

  return session.status === "user" ? session.user : null;
}
