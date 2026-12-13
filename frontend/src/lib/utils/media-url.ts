/**
 * Uploaded files are stored with an absolute URL built from STORAGE_PUBLIC_URL (for example
 * https://kazi.areabazar.com/media/onboarding/a.jpg). That host may not resolve on a developer
 * machine, while every environment serves the same files under the site's own `/media/` path
 * (Nginx in Docker, the Vite proxy in dev). Returning the same-origin path makes thumbnails
 * load everywhere; anything that is not a `/media/` URL is returned untouched.
 */
export function mediaUrl(url: string | null | undefined): string {
	if (typeof url !== 'string' || !url) return '';
	try {
		const parsed = new URL(url, 'http://placeholder.invalid');
		if (parsed.pathname.startsWith('/media/')) {
			return parsed.pathname + parsed.search;
		}
	} catch {
		/* not a URL: fall through */
	}
	return url;
}
