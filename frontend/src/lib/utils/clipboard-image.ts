/** The first image on a paste event (screenshot, copied picture, copied file), or null when the paste has none. */
export function imageFromClipboard(e: ClipboardEvent): File | null {
	const data = e.clipboardData;
	if (!data) return null;
	for (const item of Array.from(data.items ?? [])) {
		if (item.kind === 'file' && item.type.startsWith('image/')) {
			const file = item.getAsFile();
			if (file) return file;
		}
	}
	for (const file of Array.from(data.files ?? [])) {
		if (file.type.startsWith('image/')) return file;
	}
	return null;
}
