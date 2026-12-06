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
			.min(2, m('নাম কমপক্ষে ২ অক্ষরের হতে হবে', 'Name must be at least 2 characters'))
			.max(100, m('নাম ১০০ অক্ষরের বেশি হবে না', 'Name must be 100 characters or fewer')),
		name_bn: z.string().trim().max(100, m('বাংলা নাম ১০০ অক্ষরের বেশি হবে না', 'Bangla name must be 100 characters or fewer')),
		slug: z
			.string()
			.trim()
			.max(100, m('স্লাগ ১০০ অক্ষরের বেশি হবে না', 'Slug must be 100 characters or fewer'))
			.regex(/^$|^[a-z0-9]+(?:-[a-z0-9]+)*$/, m('স্লাগে শুধু ছোট ইংরেজি অক্ষর, সংখ্যা ও হাইফেন চলবে', 'Slug can only use lowercase letters, numbers and hyphens')),
		icon_url: z
			.string()
			.trim()
			.max(500, m('ছবির লিংক অনেক লম্বা', 'Image link is too long'))
			.refine((v) => v === '' || v.startsWith('/') || /^https?:\/\//i.test(v), m('ছবির লিংক / বা http(s) দিয়ে শুরু হতে হবে', 'Image link must start with / or http(s)')),
		parent_id: z.string(),
		sort_order: z
			.number(m('ক্রম একটি সংখ্যা হতে হবে', 'Order must be a number'))
			.int(m('ক্রম পূর্ণ সংখ্যা হতে হবে', 'Order must be a whole number'))
			.min(0, m('ক্রম ০ বা তার বেশি হতে হবে', 'Order must be 0 or more')),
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
