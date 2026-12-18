<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';

	onMount(() => {
		const qs = page.url.search || '';
		void goto(`/cart${qs}`, { replaceState: true });
	});
</script>

<div class="mx-auto max-w-md px-4 py-20 text-center text-sm text-slate-500">
	Redirecting to checkout...
</div>
