// SvelteKit client hooks
export const handleError = async ({
	error,
	event
}: {
	error: unknown;
	event?: { url?: URL; [key: string]: unknown };
}) => {
	console.error('Client Error on', event?.url?.pathname, ':', error);
	return {
		message: (error as Error)?.message || 'Client Exception'
	};
};
