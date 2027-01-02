export type ApiError = {
  // Error code of the API contract, or "network_error".
  code: string;
  // Field name → field code, for example { password: "too_short" }.
  fields: Record<string, string>;
};

export type Result<T> = { data: T; error?: undefined } | { data?: undefined; error: ApiError };

type Answer<T> = Promise<{ data?: T; error?: unknown; response: Response }>;

// Turns every way a request can fail into one ApiError.
export async function send<T>(request: Answer<T>): Promise<Result<T>> {
  try {
    const { data, error, response } = await request;
    return response.ok ? { data: data as T } : { error: toApiError(error) };
  } catch {
    return { error: { code: "network_error", fields: {} } };
  }
}

function toApiError(body: unknown): ApiError {
  const error = (body as { error?: { code?: unknown; details?: unknown } } | undefined)?.error;
  // Next.js answers without this format when the API application is not running.
  if (typeof error?.code !== "string") {
    return { code: "network_error", fields: {} };
  }
  const details = Array.isArray(error.details) ? (error.details as { field: string; code: string }[]) : [];
  return { code: error.code, fields: Object.fromEntries(details.map((d) => [d.field, d.code])) };
}
