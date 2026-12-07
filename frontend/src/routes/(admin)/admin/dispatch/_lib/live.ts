/** Is this socket frame the server saying the dispatch board changed? */
export function isDispatchChange(frame: string | null | undefined): boolean {
	if (!frame) return false;
	try {
		return JSON.parse(frame)?.type === 'dispatch_changed';
	} catch {
		return false;
	}
}
