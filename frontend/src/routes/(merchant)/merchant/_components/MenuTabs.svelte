<script lang="ts">
	import { page } from '$app/state';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { UtensilsCrossed, Layers } from 'lucide-svelte';

	let onCategories = $derived(page.url.pathname.startsWith('/merchant/menu/categories'));

	const base =
		'inline-flex items-center gap-2 px-4 py-2.5 text-sm font-bold border-b-2 -mb-px transition-colors shrink-0 whitespace-nowrap';
	const active = 'border-[#5B4DFF] text-[#5B4DFF]';
	const idle = 'border-transparent text-slate-500 hover:text-slate-800';
</script>

<nav class="flex items-center gap-1 border-b border-slate-200/80 overflow-x-auto scrollbar-none">
	<a href="/merchant/menu" class="{base} {onCategories ? idle : active}">
		<UtensilsCrossed class="w-4 h-4" />
		<span>{i18n.isBangla ? 'ডিশ' : 'Dishes'}</span>
	</a>
	<a href="/merchant/menu/categories" class="{base} {onCategories ? active : idle}">
		<Layers class="w-4 h-4" />
		<span>{i18n.isBangla ? 'ক্যাটাগরি' : 'Categories'}</span>
	</a>
</nav>
