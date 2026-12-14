<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';

	onMount(() => {
		const sp = page.url.searchParams;
		const next = new URLSearchParams();
		next.set('type', 'group');

		const st = sp.get('status') || '';
		if (st === 'trash') {
			next.set('archived', '1');
		} else if (st) {
			next.set('status', st);
		}
		if (sp.get('split')) next.set('split', sp.get('split')!);
		if (sp.get('q')) next.set('q', sp.get('q')!);
		if (sp.get('from')) next.set('date_from', sp.get('from')!);
		if (sp.get('to')) next.set('date_to', sp.get('to')!);
		if (sp.get('overdue') === '1') next.set('overdue', '1');
		if (sp.get('at_risk') === '1') next.set('at_risk', '1');

		void goto(`/admin/bookings?${next.toString()}`, { replaceState: true });
	});
</script>

<div class="py-16 text-center text-xs text-muted-foreground">Redirecting to Orders &amp; Bookings Hub…</div>
