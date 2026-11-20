// SvelteKit server hooks
interface RequestEventLike {
	cookies: {
		get(name: string): string | undefined;
		set(name: string, value: string, opts?: Record<string, unknown>): void;
		delete(name: string, opts?: Record<string, unknown>): void;
	};
	locals: Record<string, unknown>;
	url: URL;
	request: Request;
	[key: string]: unknown;
}

export const handle = async ({
	event,
	resolve
}: {
	event: RequestEventLike;
	resolve: (event: RequestEventLike) => Promise<Response>;
}) => {
	const hasSessionCookie = event.cookies.get('kazi_auth') === '1';
	const role = event.cookies.get('kazi_role') || null;

	(event.locals as Record<string, unknown>).authenticated = hasSessionCookie;
	(event.locals as Record<string, unknown>).role = role;

	const response = await resolve(event);
	response.headers.set('X-Content-Type-Options', 'nosniff');
	response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
	return response;
};

export const handleError = async ({
	error,
	event
}: {
	error: unknown;
	event: { url: URL; [key: string]: unknown };
}) => {
	console.error('SSR Server Error on', event?.url?.pathname, ':', error);
	return {
		message: (error as Error)?.message || 'Internal Error'
	};
};
