const ACCOUNT_PAGES = ["/", "/login", "/signup", "/confirm-email"];

// The page to open after the login, from ?next=. Only a path of this site is accepted, so
// a link to the login page cannot send the user to another site.
export function nextPath(value: unknown): string | undefined {
  if (typeof value !== "string" || !value.startsWith("/")) {
    return undefined;
  }
  const base = "http://this-site";
  return URL.canParse(value, base) && new URL(value, base).origin === base ? value : undefined;
}

// Link to the login or sign-up page that leads back to the page the user is on.
export function accountHref(pathname: "/login" | "/signup", from?: string) {
  const toAccountPage = from === undefined || ACCOUNT_PAGES.includes(from.split("?")[0]);
  return toAccountPage ? { pathname } : { pathname, query: { next: from } };
}
