import encoding from 'k6/encoding';
import http from 'k6/http';

const DEFAULT_BASE_URL = 'http://127.0.0.1:8000';
const DEFAULT_ISSUER = 'http://127.0.0.1:4444';

export const BASE_URL = __ENV.BASE_URL || DEFAULT_BASE_URL;
export const ISSUER = __ENV.K6_ISSUER || DEFAULT_ISSUER;

/**
 * Fetch an access token from Hydra using the client credentials grant.
 * Returns null when no client credentials are provided: scenarios then
 * exercise the API anonymously.
 *
 * Note: go-model does not enforce authentication yet, so anonymous runs
 * are the default. Once auth is ported from python-model, provide
 * K6_CLIENT_ID / K6_CLIENT_SECRET to authenticate.
 */
export function authenticate() {
  const clientId = __ENV.K6_CLIENT_ID;
  const clientSecret = __ENV.K6_CLIENT_SECRET;
  if (!clientId || !clientSecret) {
    return null;
  }
  const credentials = encoding.b64encode(`${clientId}:${clientSecret}`);
  const response = http.post(
    `${ISSUER}oauth2/token`,
    {
      grant_type: 'client_credentials',
      scope: 'users:read users:write',
    },
    {
      tags: { name: 'oauth2_token' },
      // The Hydra client uses the default
      // token_endpoint_auth_method=client_secret_basic.
      headers: { Authorization: `Basic ${credentials}` },
    },
  );
  if (response.status !== 200) {
    throw new Error(`Token request failed (${response.status}): ${response.body}`);
  }
  return response.json('access_token');
}

export function authHeaders(token) {
  return token ? { headers: { Authorization: `Bearer ${token}` } } : {};
}

export const availabilityThresholds = {
  http_req_failed: ['rate<0.01'],
  checks: ['rate>0.99'],
};
