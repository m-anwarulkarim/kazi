import type { Folder } from 'lucide-svelte';

/** any lucide icon (they all share one shape) */
export type IconComponent = typeof Folder;

/** what the shared tree table needs to know about one category, whatever kind of category it is */
export interface TableNode {
	id: string;
	parent_id?: string | null;
	name: string;
	name_bn?: string | null;
	slug?: string | null;
	icon_url?: string | null;
	sort_order: number;
	is_active: boolean;
	children?: TableNode[];
}

export interface ParentOption {
	id: string;
	/** the full path, e.g. "Drinks › Cold › Cola", so equal names stay tell-apart-able in deep trees */
	label: string;
}

/** the fields every category form edits */
export interface CategoryFormValues {
	name: string;
	name_bn: string;
	slug: string;
	icon_url: string;
	parent_id: string;
	sort_order: number;
	is_active: boolean;
}

export const emptyCategoryForm = (): CategoryFormValues => ({
	name: '',
	name_bn: '',
	slug: '',
	icon_url: '',
	parent_id: '',
	sort_order: 1,
	is_active: true
});

export interface KpiItem {
	key: string;
	label: string;
	value: number | string;
	tone: 'slate' | 'emerald' | 'amber' | 'sky' | 'rose';
	icon: IconComponent;
	/** when set the card works as a filter button */
	onclick?: () => void;
	active?: boolean;
}

export type StatusFilter = 'all' | 'active' | 'inactive';
