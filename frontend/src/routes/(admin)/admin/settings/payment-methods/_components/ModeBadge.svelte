<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import type { Mode } from '../_lib/types';

	let { mode, large = false }: { mode: Mode; large?: boolean } = $props();
</script>

<span
	class="inline-flex items-center rounded-md font-black tracking-wider {large ? 'px-3 py-1 text-xs' : 'px-1.5 py-0.5 text-[10px]'} {mode ===
	'live'
		? 'bg-rose-600 text-white'
		: 'bg-amber-100 text-amber-800 dark:bg-amber-950/60 dark:text-amber-300'}"
>
	{mode === 'live' ? t('pm_live') : t('pm_sandbox')}
</span>
