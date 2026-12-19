import { redirect } from '@sveltejs/kit';

/** Calls and operator routing are managed in the central call-center app. */
export function load() {
	redirect(307, 'https://call.kaziai.tech/admin');
}
