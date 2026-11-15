<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	onMount(() => {
		goto('/profile', { replaceState: true });
	});
</script>

<div class="p-8 text-center text-sm text-slate-500">
	প্রোফাইলে রিডাইরেক্ট হচ্ছে...
</div>
