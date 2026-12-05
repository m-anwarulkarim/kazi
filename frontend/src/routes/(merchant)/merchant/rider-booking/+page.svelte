<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	onMount(() => {
		goto('/merchant/deliveries', { replaceState: true });
	});
</script>

<div class="p-8 text-center text-muted-foreground text-sm">
	Redirecting to /merchant/deliveries...
</div>
