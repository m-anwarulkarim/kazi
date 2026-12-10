/**
 * Unified localized text resolver for catalog & platform entities.
 *
 * Lookup priority:
 * 1. entity.translations?.[locale]?.[field]
 * 2. Legacy column entity?.[`${field}_${locale}`] (e.g. name_bn, title_bn, label_bn)
 * 3. Primary single-input column entity?.[field]
 * 4. Legacy English column entity?.[`${field}_en`]
 */
export function resolveLocalized(
	entity: Record<string, any> | null | undefined,
	field: string,
	locale: string = 'en'
): string {
	if (!entity) return '';

	const normalizedLocale = (locale || 'en').toLowerCase().split('-')[0];

	const translations = entity.translations;
	if (translations && typeof translations === 'object') {
		const locBucket = translations[normalizedLocale];
		if (locBucket && typeof locBucket === 'object') {
			const val = locBucket[field];
			if (typeof val === 'string' && val.trim() !== '') {
				return val;
			}
		}
	}

	if (normalizedLocale !== 'en') {
		const legacyLocVal = entity[`${field}_${normalizedLocale}`];
		if (typeof legacyLocVal === 'string' && legacyLocVal.trim() !== '') {
			return legacyLocVal;
		}
	}

	const primaryVal = entity[field];
	if (typeof primaryVal === 'string' && primaryVal.trim() !== '') {
		return primaryVal;
	}

	const legacyEnVal = entity[`${field}_en`];
	if (typeof legacyEnVal === 'string' && legacyEnVal.trim() !== '') {
		return legacyEnVal;
	}

	return '';
}

/**
 * Detects whether text contains Bengali Unicode characters (\u0980-\u09FF).
 */
export function containsBengali(text: string): boolean {
	return /[\u0980-\u09FF]/.test(text);
}
