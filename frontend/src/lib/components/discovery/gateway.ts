/** What the gateway cards say about the products behind each door. */
export interface GatewayProduct {
	image_urls?: string[];
	country_code?: string;
	estimated_days?: number;
}

/** Up to three different real product pictures. */
export function collageOf(products: GatewayProduct[]): string[] {
	const seen = new Set<string>();
	for (const p of products) {
		const src = p.image_urls?.[0];
		if (src) seen.add(src);
		if (seen.size === 3) break;
	}
	return [...seen];
}

export function summarizeGlobal(products: GatewayProduct[]): { countries: number; fastestDays: number | null } {
	const countries = new Set(products.map((p) => p.country_code).filter(Boolean));
	const days = products.map((p) => p.estimated_days ?? 0).filter((d) => d > 0);
	return { countries: countries.size, fastestDays: days.length ? Math.min(...days) : null };
}
