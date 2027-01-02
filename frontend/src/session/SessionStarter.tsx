"use client";

import { useEffect } from "react";
import { startSession } from "./session";

export function SessionStarter() {
  useEffect(startSession, []);
  return null;
}
