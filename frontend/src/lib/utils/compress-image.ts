/**
 * Client-side image pre-compression.
 *
 * Before uploading, the browser resizes the image to fit `maxDim` on the longest
 * side and re-encodes it as WebP (lossy, `quality`).  This slashes upload time
 * and bandwidth — a 12 MB phone photo becomes ~200 KB before it even leaves the
 * browser.
 *
 * Usage (in api.upload):
 *   const compressed = await compressImage(file, { maxDim: 1920, quality: 0.82 });
 *   formData.set('file', compressed, 'image.webp');
 */

export interface CompressOpts {
	/** Longest side in pixels. Default 1920. */
	maxDim?: number;
	/** WebP quality 0–1. Default 0.82. */
	quality?: number;
}

const DEFAULT_MAX_DIM = 1920;
const DEFAULT_QUALITY = 0.82;
const MAX_INPUT_SIZE = 15 * 1024 * 1024; // 15 MB — matches backend

/**
 * Compress an image File to WebP using the browser's native Canvas API.
 * Falls through (returns the original file) for GIFs (animated) and tiny files.
 */
export async function compressImage(file: File, opts: CompressOpts = {}): Promise<File> {
	// Skip non-images and GIFs (can't compress animated GIFs in Canvas)
	if (!file.type.startsWith('image/') || file.type === 'image/gif') {
		return file;
	}

	// Skip tiny files (< 100 KB) — not worth the CPU
	if (file.size < 100 * 1024) {
		return file;
	}

	// Skip files that are already small WebP
	if (file.type === 'image/webp' && file.size < 300 * 1024) {
		return file;
	}

	const maxDim = opts.maxDim ?? DEFAULT_MAX_DIM;
	const quality = opts.quality ?? DEFAULT_QUALITY;

	try {
		const bitmap = await createImageBitmap(file);
		let { width, height } = bitmap;

		// Fit to maxDim
		if (width > maxDim || height > maxDim) {
			if (width >= height) {
				height = Math.round((height * maxDim) / width);
				width = maxDim;
			} else {
				width = Math.round((width * maxDim) / height);
				height = maxDim;
			}
		}

		const canvas = new OffscreenCanvas(width, height);
		const ctx = canvas.getContext('2d');
		if (!ctx) return file;

		ctx.drawImage(bitmap, 0, 0, width, height);
		bitmap.close();

		// Encode as WebP
		const blob = await canvas.convertToBlob({ type: 'image/webp', quality });

		// Only use the compressed version if it's actually smaller
		if (blob.size >= file.size) {
			return file;
		}

		return new File([blob], file.name.replace(/\.[^.]+$/, '.webp'), {
			type: 'image/webp',
			lastModified: Date.now()
		});
	} catch {
		// Canvas API not available or decode failed — send original, let backend handle it
		return file;
	}
}

/**
 * Compress the 'file' field in a FormData before upload.
 * Returns the same FormData instance with the file replaced.
 */
export async function compressFormDataImage(
	formData: FormData,
	fieldName = 'file',
	opts: CompressOpts = {}
): Promise<FormData> {
	const entry = formData.get(fieldName);
	if (!(entry instanceof File)) return formData;

	const compressed = await compressImage(entry, opts);
	if (compressed !== entry) {
		formData.set(fieldName, compressed, compressed.name);
	}
	return formData;
}
