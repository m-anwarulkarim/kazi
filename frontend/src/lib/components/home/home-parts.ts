/** Splits the home layout so Worldwide and Collection stay closed until the visitor opens one. */
import type { HomeSection } from './home-types';

export type HomePart = 'global' | 'collection';

export function partOf(section: HomeSection): HomePart | 'local' {
	if (section.type === 'global_services') return 'global';
	if (section.type === 'collection_teaser') return 'collection';
	const scope = section.config.scope;
	return scope === 'global' || scope === 'collection' ? scope : 'local';
}

export interface HomeParts {
	/** local sections shown above the chooser */
	before: HomeSection[];
	/** local sections shown below whatever is opened (adverts, trust strip) */
	after: HomeSection[];
	global: HomeSection[];
	collection: HomeSection[];
	/** the doors to offer, in the admin's order */
	offered: HomePart[];
}

export function splitHome(sections: HomeSection[]): HomeParts {
	const out: HomeParts = { before: [], after: [], global: [], collection: [], offered: [] };
	for (const section of sections) {
		const part = partOf(section);
		if (part === 'local') {
			(out.offered.length ? out.after : out.before).push(section);
			continue;
		}
		if (!out.offered.includes(part)) out.offered.push(part);
		// the old teaser is the door itself, not content behind it
		if (section.type !== 'collection_teaser') out[part].push(section);
	}
	return out;
}
