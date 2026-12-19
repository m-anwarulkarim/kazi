import type { Handle, HandleServerError } from '@sveltejs/kit/hooks';

const BACKEND_URL = process.env.BACKEND_INTERNAL_URL || (process.env.NODE_ENV === 'production' ? 'http://backend:8000' : 'http://localhost:8000');
const SEAWEEDFS_URL = process.env.SEAWEEDFS_INTERNAL_URL || (process.env.NODE_ENV === 'production' ? 'http://seaweedfs:8333' : 'http://localhost:9000');

export const handle: Handle = async ({ event, resolve }) => {
	const pathname = event.url.pathname;

	// Proxy /api/* to the backend server (for direct access on port 3000 or SSR calls)
	if (pathname.startsWith('/api/')) {
		// WebSocket upgrade requests cannot be handled by standard fetch proxy
		if (pathname.includes('/ws') || event.request.headers.get('upgrade')?.toLowerCase() === 'websocket') {
			return new Response('WebSocket upgrade required - connect to backend directly', { status: 426 });
		}

		const targetUrl = `${BACKEND_URL}${pathname}${event.url.search}`;
		const reqHeaders = new Headers(event.request.headers);
		reqHeaders.delete('host');
		reqHeaders.delete('upgrade');
		reqHeaders.delete('connection');

		try {
			const hasBody = event.request.method !== 'GET' && event.request.method !== 'HEAD';
			const body = hasBody ? await event.request.arrayBuffer() : undefined;

			const backendRes = await fetch(targetUrl, {
				method: event.request.method,
				headers: reqHeaders,
				body,
				// @ts-ignore
				duplex: 'half'
			});

			const resHeaders = new Headers(backendRes.headers);
			resHeaders.delete('content-encoding');
			resHeaders.delete('content-length');

			return new Response(backendRes.body, {
				status: backendRes.status,
				statusText: backendRes.statusText,
				headers: resHeaders
			});
		} catch (err) {
			console.error('Proxy to backend failed:', err);
			return new Response(JSON.stringify({ success: false, message: 'Backend proxy error' }), {
				status: 502,
				headers: { 'Content-Type': 'application/json' }
			});
		}
	}

	// Proxy /media/* to SeaweedFS (for images/media on port 3000) — strictly read-only
	if (pathname.startsWith('/media/')) {
		if (event.request.method !== 'GET' && event.request.method !== 'HEAD') {
			return new Response('Method Not Allowed', { status: 405, headers: { Allow: 'GET, HEAD' } });
		}
		let decodedPath = pathname;
		try {
			decodedPath = decodeURIComponent(pathname);
		} catch {
			return new Response('Bad Request', { status: 400 });
		}
		if (decodedPath.includes('..') || decodedPath.includes('\\') || decodedPath.includes('\0')) {
			return new Response('Bad Request', { status: 400 });
		}
		const mediaPath = pathname.replace(/^\/media\//, '/kazi-media/');
		const seaweedUrl = `${SEAWEEDFS_URL}${mediaPath}${event.url.search}`;
		const forwardHeaders = new Headers();
		for (const h of ['accept', 'if-none-match', 'if-modified-since', 'range']) {
			const v = event.request.headers.get(h);
			if (v) forwardHeaders.set(h, v);
		}
		try {
			const seaweedRes = await fetch(seaweedUrl, {
				method: event.request.method,
				headers: forwardHeaders
			});
			const resHeaders = new Headers(seaweedRes.headers);
			resHeaders.delete('content-encoding');
			resHeaders.delete('content-length');
			return new Response(seaweedRes.body, {
				status: seaweedRes.status,
				statusText: seaweedRes.statusText,
				headers: resHeaders
			});
		} catch (err) {
			return new Response('Not found', { status: 404 });
		}
	}

	const hasSessionCookie = event.cookies.get('kazi_auth') === '1';
	const role = event.cookies.get('kazi_role') || null;

	(event.locals as Record<string, unknown>).authenticated = hasSessionCookie;
	(event.locals as Record<string, unknown>).role = role;

	const response = await resolve(event);
	response.headers.set('X-Content-Type-Options', 'nosniff');
	response.headers.set('X-Frame-Options', 'DENY');
	response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
	response.headers.set('Permissions-Policy', 'camera=(self "https://call.kaziai.tech"), microphone=(self "https://call.kaziai.tech"), geolocation=(self)');
	if (event.url.protocol === 'https:') {
		response.headers.set('Strict-Transport-Security', 'max-age=31536000; includeSubDomains');
	}
	const contentType = response.headers.get('content-type') || '';
	if (contentType.includes('text/html')) {
		response.headers.set('Cache-Control', 'no-cache, no-store, must-revalidate');
	}
	return response;
};

export const handleError: HandleServerError = async ({ error, event }) => {
	console.error('SSR Server Error on', event?.url?.pathname, ':', error);
	return {
		message: 'Internal Server Error'
	};
};
