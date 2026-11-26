<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';

	onMount(() => {
		void goto('/admin/fleet/live-map', { replaceState: true });
	});
</script>

<div class="flex h-64 items-center justify-center">
	<div class="h-8 w-8 animate-spin rounded-full border-4 border-[#5B4DFF] border-t-transparent"></div>
</div>
