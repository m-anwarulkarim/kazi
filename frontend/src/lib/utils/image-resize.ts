/**
 * Downscales an image file in the browser before it's uploaded. A phone-camera
 * photo (often 3000x4000px, several MB) takes noticeably longer to upload and
 * for a vision model to process than a resized copy — this keeps the longest
 * side under `maxDimension` so AI image search feels near-instant instead of
 * spending most of its time moving and encoding pixels the model doesn't need.
 */
export async function resizeImageFile(
	file: File,
	maxDimension = 1024,
	quality = 0.82
): Promise<File> {
	if (!file.type.startsWith('image/') || file.type === 'image/svg+xml') return file;

	const bitmap = await createImageBitmap(file).catch(() => null);
	if (!bitmap) return file;

	const scale = Math.min(1, maxDimension / Math.max(bitmap.width, bitmap.height));
	if (scale === 1) {
		bitmap.close();
		return file;
	}

	const canvas = document.createElement('canvas');
	canvas.width = Math.round(bitmap.width * scale);
	canvas.height = Math.round(bitmap.height * scale);
	const ctx = canvas.getContext('2d');
	if (!ctx) {
		bitmap.close();
		return file;
	}
	ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
	bitmap.close();

	const blob = await new Promise<Blob | null>((resolve) =>
		canvas.toBlob(resolve, 'image/jpeg', quality)
	);
	if (!blob) return file;

	return new File([blob], file.name.replace(/\.\w+$/, '.jpg'), { type: 'image/jpeg' });
}
