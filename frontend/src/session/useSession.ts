import { useSyncExternalStore } from "react";
import { getSession, LOADING, subscribe, type Session } from "./session";

export function useSession(): Session {
  return useSyncExternalStore(subscribe, getSession, () => LOADING);
}
