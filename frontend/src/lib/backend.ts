// Backend API URL resolution and health check.
//
// The frontend is served from a different origin than the backend API:
//   - local development: the backend runs on localhost:8090
//   - production: the backend lives on an "api." subdomain of the site
//     (test.com -> api.test.com, myapp.test.com -> api.myapp.test.com)

const HEALTH_PATH = '/healthz';
const HEALTH_TIMEOUT_MS = 3_000;
const LOCAL_BACKEND_URL = 'http://localhost:8090';

// Hostnames that count as "local": loopback addresses and the .localhost TLD
// (which always resolves to loopback, see RFC 6761).
const LOCAL_HOSTNAMES = new Set(['localhost', '::1', '0.0.0.0']);

/** Returns true if the given hostname refers to the local machine. */
export function isLocalHost(hostname: string): boolean {
	const h = hostname.replace(/^\[|\]$/g, '').toLowerCase();
	return (
		LOCAL_HOSTNAMES.has(h) ||
		h.endsWith('.localhost') ||
		/^127\./.test(h) // IPv4 loopback range
	);
}

/**
 * Resolves the backend base URL for a page served from `hostname` over
 * `protocol`. Pure function of its inputs so it can be tested directly.
 */
export function resolveBackendBaseUrl(hostname: string, protocol: string): string {
	if (isLocalHost(hostname)) {
		return LOCAL_BACKEND_URL;
	}
	return `${protocol}//api.${hostname}`;
}

/** The backend base URL for the current page (browser only). */
export function backendBaseUrl(): string {
	if (typeof window === 'undefined') {
		return LOCAL_BACKEND_URL;
	}
	return resolveBackendBaseUrl(window.location.hostname, window.location.protocol);
}

/**
 * Pings the backend health endpoint. Resolves to true if the backend
 * answered with a 2xx within the timeout, false otherwise.
 */
export async function checkBackendHealth(): Promise<boolean> {
	const controller = new AbortController();
	const timer = setTimeout(() => controller.abort(), HEALTH_TIMEOUT_MS);
	try {
		const response = await fetch(`${backendBaseUrl()}${HEALTH_PATH}`, {
			signal: controller.signal,
		});
		return response.ok;
	} catch {
		return false;
	} finally {
		clearTimeout(timer);
	}
}