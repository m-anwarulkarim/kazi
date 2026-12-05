import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

// "Book rider" became "Deliveries": keep old links and bookmarks working.
export const load: PageLoad = () => {
	throw redirect(308, '/merchant/deliveries');
};
