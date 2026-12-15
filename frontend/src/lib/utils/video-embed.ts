import { mediaUrl } from './media-url';

export type ParsedVideoSource =
	| { kind: 'iframe'; embedUrl: string; provider: 'youtube' | 'vimeo' | 'facebook' }
	| { kind: 'video'; src: string }
	| { kind: 'unknown' };

interface EmbedOpts {
	autoplay?: boolean;
	muted?: boolean;
	loop?: boolean;
}

/**
 * Resolves a Reel or Live Stream URL into either an embeddable iframe (YouTube, YouTube Shorts,
 * YouTube Live, Vimeo, Facebook Video) or a direct HTML5 <video> source (.mp4, .webm, .mov, /uploads/...).
 */
export function parseVideoEmbed(rawUrl?: string | null, opts: EmbedOpts = {}): ParsedVideoSource {
	const raw = (rawUrl || '').trim();
	if (!raw) return { kind: 'unknown' };

	// Direct video files or uploaded app media
	if (
		raw.startsWith('/uploads/') ||
		raw.startsWith('/media/') ||
		/\.(mp4|webm|mov|m4v|ogv)(\?|#|$)/i.test(raw)
	) {
		return { kind: 'video', src: mediaUrl(raw) };
	}

	let parsed: URL;
	try {
		parsed = new URL(raw);
	} catch {
		return { kind: 'unknown' };
	}
	const host = parsed.hostname.toLowerCase().replace(/^www\./, '');
	const path = parsed.pathname;

	// 1. YouTube (watch?v=, youtu.be/, shorts/, live/, embed/)
	let ytId = '';
	if (host === 'youtu.be') {
		ytId = path.split('/').filter(Boolean)[0] || '';
	} else if (host === 'youtube.com' || host === 'm.youtube.com' || host === 'youtube-nocookie.com') {
		if (path === '/watch') {
			ytId = parsed.searchParams.get('v') || '';
		} else {
			const m = path.match(/^\/(shorts|embed|live|v)\/([A-Za-z0-9_-]{6,})/);
			if (m) ytId = m[2];
		}
	}
	if (ytId) {
		const params = new URLSearchParams({
			playsinline: '1',
			rel: '0',
			modestbranding: '1',
			autoplay: opts.autoplay ? '1' : '0',
			mute: opts.muted !== false ? '1' : '0'
		});
		if (opts.loop) {
			params.set('loop', '1');
			params.set('playlist', ytId);
		}
		return {
			kind: 'iframe',
			provider: 'youtube',
			embedUrl: `https://www.youtube-nocookie.com/embed/${encodeURIComponent(ytId)}?${params.toString()}`
		};
	}

	// 2. Vimeo (vimeo.com/<id> or player.vimeo.com/video/<id>)
	if (host === 'vimeo.com' || host === 'player.vimeo.com') {
		const m = path.match(/\/(?:video\/)?(\d{5,})/);
		if (m) {
			const params = new URLSearchParams({
				autoplay: opts.autoplay ? '1' : '0',
				muted: opts.muted !== false ? '1' : '0',
				loop: opts.loop ? '1' : '0'
			});
			return {
				kind: 'iframe',
				provider: 'vimeo',
				embedUrl: `https://player.vimeo.com/video/${m[1]}?${params.toString()}`
			};
		}
	}

	// 3. Facebook Video / Reel (facebook.com/.../videos/..., facebook.com/reel/..., fb.watch/...)
	if (
		host === 'fb.watch' ||
		((host === 'facebook.com' || host === 'm.facebook.com') &&
			(path.includes('/videos/') || path.includes('/reel/') || path.includes('/watch')))
	) {
		const params = new URLSearchParams({
			href: raw,
			show_text: 'false',
			autoplay: opts.autoplay ? 'true' : 'false'
		});
		return {
			kind: 'iframe',
			provider: 'facebook',
			embedUrl: `https://www.facebook.com/plugins/video.php?${params.toString()}`
		};
	}

	// Fallback: treat URLs explicitly containing video streams as direct HTML5 video
	if (raw.includes('video') || raw.includes('/uploads/')) {
		return { kind: 'video', src: mediaUrl(raw) };
	}

	return { kind: 'unknown' };
}
