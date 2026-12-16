import { useOutletContext } from "react-router";

import { NotLoggedInError } from "../api/client";

export interface AdminContext {
  loggedOut: () => void;
}

export function useAdmin(): AdminContext {
  return useOutletContext<AdminContext>();
}

/** Returns the message to show, or null when the login has expired and the login form takes over. */
export function failureMessage(
  admin: AdminContext,
  error: unknown,
  fallback: string,
): string | null {
  if (error instanceof NotLoggedInError) {
    admin.loggedOut();
    return null;
  }
  return fallback;
}
