/**
 * @deprecated The search screen now shows real merchants from
 * GET /restaurants/search/trending. Kept empty so older imports still compile.
 */
export const featuredBrands: Array<{
	id: string;
	name: string;
	query: string;
	slug: string;
	href: string;
	keywords?: string[];
	logoUrl: string;
}> = [];
