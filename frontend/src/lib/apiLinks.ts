// The two links a script or a coding agent needs to use the Pago API.
//
// apiBaseUrl is VITE_API_URL: the API origin in production, empty in
// development, where the API is reached through the page's own origin.
export interface ApiLinks {
  endpoint: string;
  docs: string;
}

export function apiLinks(apiBaseUrl: string, pageOrigin: string): ApiLinks {
  const origin = (apiBaseUrl || pageOrigin).replace(/\/+$/, "");
  return { endpoint: `${origin}/web/api`, docs: `${origin}/web/api/openapi.json` };
}

// agentNote is a short text with everything an agent needs but the key.
export function agentNote(links: ApiLinks): string {
  return [
    "Pago API",
    `Endpoint: ${links.endpoint}`,
    `Docs (OpenAPI): ${links.docs}`,
    "Auth: send the header Authorization: Bearer <API key>",
    "Limit: 400 requests per minute. On 429, wait for the Retry-After seconds.",
  ].join("\n");
}
