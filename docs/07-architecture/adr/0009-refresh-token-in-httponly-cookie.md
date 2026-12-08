# ADR-0009: Keep the refresh token in an HttpOnly cookie

- **Status:** Proposed
- **Date:** 08.12.2026

## Context

Authenticated requests use an access token for 15 minutes and a refresh token for 30 days (NFR-SEC-02). The main client is the web application in a browser. The refresh token gives access to the account for 30 days, so it must be hard to steal: the system follows the OWASP Top 10 recommendations for authentication (NFR-SEC-08). The API contract (`backend/api/openapi.yaml`, DIP-31) has to say where each token is kept.

Three options were considered:

1. **Both tokens in the response body, stored by the web application in `localStorage`.** Simple, but any script that runs on the page, for example through an XSS error, can read both tokens.
2. **Both tokens in the response body, kept only in memory.** Scripts can still read them while the page is open, and the user is logged out after every page reload.
3. **Access token in the response body and kept in memory; refresh token in an `HttpOnly` cookie.** The browser sends the cookie itself, and scripts on the page cannot read it.

## Decision

Option 3.

- `POST /auth/login` returns the access token in the response body. The web application keeps it in memory and sends it in the `Authorization: Bearer` header.
- The API sets the refresh token in the cookie `refresh_token` with the attributes `HttpOnly`, `SameSite=Strict` and `Path=/api/v1/auth`. In a deployed environment the attribute `Secure` is added, because all traffic uses HTTPS (NFR-SEC-07).
- `POST /auth/refresh` reads the cookie, returns a new access token and replaces the refresh token with a new one. The old refresh token is revoked.
- `POST /auth/logout` revokes the refresh token and clears the cookie.
- The browser calls the API through the same origin as the web application: Next.js forwards `/api/v1` to the API application.

## Consequences

- Scripts on the page cannot read the refresh token. An attacker who gets an access token can use it for at most 15 minutes.
- `SameSite=Strict` and the path `/api/v1/auth` mean the browser sends the cookie only to the authentication endpoints and only from pages of the same site.
- After a page reload the web application calls `POST /auth/refresh` to get a new access token.
- A refresh token can be used only once: a token that has already been replaced is rejected.
- The web application (DIP-30) and the local environment (DIP-29) must serve the web application and the API under one origin.
- Example 2 in [`api-examples.md`](../../08-prototype/api-examples.md) no longer returns the refresh token in the response body.
