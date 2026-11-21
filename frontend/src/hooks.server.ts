import type { Handle, HandleServerError } from '@sveltejs/kit/hooks';

export const handle: Handle = async ({ event, resolve }) => {
	const hasSessionCookie = event.cookies.get('kazi_auth') === '1';
	const role = event.cookies.get('kazi_role') || null;

	(event.locals as Record<string, unknown>).authenticated = hasSessionCookie;
	(event.locals as Record<string, unknown>).role = role;

	const response = await resolve(event);
	response.headers.set('X-Content-Type-Options', 'nosniff');
	response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
	return response;
};

export const handleError: HandleServerError = async ({ error, event }) => {
	console.error('SSR Server Error on', event?.url?.pathname, ':', error);
	return {
		message: (error as Error)?.message || 'Internal Error'
	};
};
