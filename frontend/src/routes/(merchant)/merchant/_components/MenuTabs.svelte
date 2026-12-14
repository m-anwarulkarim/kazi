<script lang="ts">
	import { page } from '$app/state';
	import { t } from '$lib/i18n/index.svelte.js';
	import { merchantStore } from '../_lib/merchant.svelte';
	import VerticalIcon from '$lib/components/shared/VerticalIcon.svelte';
	import PresenceAvatars from '$lib/components/shared/PresenceAvatars.svelte';
	import { presence } from '$lib/stores/presence.svelte';
	import { Layers } from 'lucide-svelte';

	let onCategories = $derived(page.url.pathname.startsWith('/merchant/menu/categories'));
	let terms = $derived(merchantStore.terminology);

	const base =
		'inline-flex items-center gap-2 px-4 py-2.5 text-sm font-bold border-b-2 -mb-px transition-colors shrink-0 whitespace-nowrap';
	const active = 'border-primary text-primary';
	const idle = 'border-transparent text-muted-foreground hover:text-foreground';
</script>

<nav class="flex items-center gap-1 border-b border-border/80 overflow-x-auto scrollbar-none">
	<a href="/merchant/menu/categories" class="{base} {onCategories ? active : idle}">
		<Layers class="w-4 h-4" />
		<span>{t('p4_categories')}</span>
		<PresenceAvatars users={presence.othersOnRoute('/merchant/menu/categories')} size="xs" max={2} />
	</a>
	<a href="/merchant/menu" class="{base} {onCategories ? idle : active}">
		<VerticalIcon key={terms.iconKey} class="w-4 h-4" />
		<span>{terms.itemPlural}</span>
		<PresenceAvatars users={presence.othersOnRoute('/merchant/menu')} size="xs" max={2} />
	</a>
</nav>
