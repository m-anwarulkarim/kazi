import type { RequestHandler } from './$types';

export const POST: RequestHandler = async ({ request }) => {
	const body = await request.text();
	const authHeader = request.headers.get('authorization') || '';
	const backendUrl = process.env.INTERNAL_API_URL || 'http://backend:8000/api/v1';

	const upstream = await fetch(`${backendUrl}/ai/chat/stream`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
			...(authHeader ? { Authorization: authHeader } : {})
		},
		body
	});

	return new Response(upstream.body, {
		status: upstream.status,
		headers: {
			'Content-Type': 'text/event-stream',
			'Cache-Control': 'no-cache',
			Connection: 'keep-alive'
		}
	});
};
