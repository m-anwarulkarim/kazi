import { MediaQuery } from 'svelte/reactivity';

const desktop = new MediaQuery('min-width: 1024px');

/** How many products or stores a section shows before "see more": 8 on phones, double on desktop. */
export function sectionSize(): number {
	return desktop.current ? 16 : 8;
}
