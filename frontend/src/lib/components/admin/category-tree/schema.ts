import { z } from 'zod';

/**
 * Validation for the category form (same rules for every kind of category).
 * Messages are written for the language the admin is using, so each field can show its own error.
 */
export function categoryFormSchema(isBn: boolean) {
	const m = (bn: string, en: string) => (isBn ? bn : en);

	return z.object({
		name: z
			.string()
			.trim()
			.min(2, m('Name must be at least 2 characters', 'Name must be at least 2 characters'))
			.max(100, m('Name must be 100 characters or fewer', 'Name must be 100 characters or fewer')),
		name_bn: z.string().trim().max(100, m('Bangla name must be 100 characters or fewer', 'Bangla name must be 100 characters or fewer')),
		slug: z
			.string()
			.trim()
			.max(100, m('Slug must be 100 characters or fewer', 'Slug must be 100 characters or fewer'))
			.regex(/^$|^[a-z0-9]+(?:-[a-z0-9]+)*$/, m('Slug can only use lowercase letters, numbers and hyphens', 'Slug can only use lowercase letters, numbers and hyphens')),
		icon_url: z
			.string()
			.trim()
			.max(500, m('Image link is too long', 'Image link is too long'))
			.refine((v) => v === '' || v.startsWith('/') || /^https?:\/\//i.test(v), m('Image link must start with / or http(s)', 'Image link must start with / or http(s)')),
		parent_id: z.string(),
		sort_order: z
			.number(m('Order must be a number', 'Order must be a number'))
			.int(m('Order must be a whole number', 'Order must be a whole number'))
			.min(0, m('Order must be 0 or more', 'Order must be 0 or more')),
		is_active: z.boolean()
	});
}

/** the order in which the form's fields appear, so the first invalid one can be focused */
export const CATEGORY_FIELD_ORDER = ['name', 'name_bn', 'slug', 'icon_url', 'sort_order'] as const;

export const CATEGORY_FIELD_IDS: Record<string, string> = {
	name: 'cat-name',
	name_bn: 'cat-name-bn',
	slug: 'cat-slug',
	icon_url: 'cat-icon',
	sort_order: 'cat-sort'
};
