import createClient from "openapi-fetch";
import type { components, paths } from "./schema";

// Typed client of the SerpinEdu API (DIP-31). The types in schema.d.ts are generated from
// backend/api/openapi.yaml with `npm run api:types`; run it again after every change of the contract.

// In the browser the API is called on the same origin, and Next.js forwards /api/v1 to the API
// application, so the refresh token cookie works (ADR-0009). On the server (Server Components)
// the API application is called directly.
const baseUrl =
  typeof window === "undefined"
    ? `${process.env.API_URL ?? "http://localhost:8080"}/api/v1`
    : "/api/v1";

export const api = createClient<paths>({ baseUrl });

// Schemas of the API, e.g. Schemas["CourseSummary"] or Schemas["Error"].
export type Schemas = components["schemas"];
