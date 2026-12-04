/**
 * Which URLs belong to a standalone portal (Admin / Merchant / Rider) with its own theme, and which
 * are public pages that merely live under those URL prefixes.
 *
 * `/merchant/register*` (and its phone/email verification steps) is the public sign-up flow: it
 * renders inside the main site chrome (Navbar, Footer), so it must follow the PUBLIC theme. Every
 * place that decides "portal theme or public theme" has to use this one function; when they
 * disagreed the two themes fought each other and the page only looked right after a reload.
 */
export function isPortalPath(path: string): boolean {
	if (path === '/merchant/register' || path.startsWith('/merchant/register/')) return false;
	return (
		path === '/admin' || path.startsWith('/admin/') ||
		path === '/merchant' || path.startsWith('/merchant/') ||
		path === '/rider' || path.startsWith('/rider/')
	);
}
