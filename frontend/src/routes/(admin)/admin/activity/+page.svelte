<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';
	import { t } from '$lib/i18n/index.svelte.js';

	onMount(() => {
		goto('/admin/my-activity', { replaceState: true });
	});
</script>

<div class="p-8 text-center text-sm text-slate-500">
	{t('act_redirecting')}
</div>
