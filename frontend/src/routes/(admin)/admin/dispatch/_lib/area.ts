/** The board's area filter: '' = everywhere, 'unknown', or 'zone:<id>' / 'city:<id>' / 'country:<id>'. */
const AREA = /^(zone|city|country):([0-9a-f-]{36})$/i;

/** Anything unreadable (a hand-edited link) means "everywhere". */
export function parseAreaValue(value: string | null | undefined): string {
	if (value === 'unknown') return value;
	return value && AREA.test(value) ? value : '';
}

export function areaQuery(value: string): Record<string, string> {
	if (value === 'unknown') return { area: 'unknown' };
	const hit = AREA.exec(value);
	return hit ? { [hit[1].toLowerCase()]: hit[2] } : {};
}

export interface AreaRow {
	zone_id: string;
	zone: string;
	city_id: string;
	city: string;
	country_id: string;
	country: string;
}

export interface AreaGroups {
	countries: { id: string; name: string }[];
	cities: { id: string; name: string }[];
	zones: { id: string; name: string }[];
}

export function groupAreas(rows: AreaRow[]): AreaGroups {
	const countries = new Map<string, string>();
	const cities = new Map<string, string>();
	for (const r of rows) {
		countries.set(r.country_id, r.country);
		cities.set(r.city_id, `${r.city}, ${r.country}`);
	}
	const list = (m: Map<string, string>) => [...m].map(([id, name]) => ({ id, name }));
	return {
		countries: list(countries),
		cities: list(cities),
		zones: rows.map((r) => ({ id: r.zone_id, name: `${r.zone}, ${r.city}` }))
	};
}
