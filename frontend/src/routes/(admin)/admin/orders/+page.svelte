<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';

	const STATUS_MAP: Record<string, string> = {
		PLACED: 'placed',
		PENDING: 'placed',
		CONFIRMED: 'confirmed',
		PREPARING: 'preparing',
		READY_FOR_PICKUP: 'ready',
		READY: 'ready',
		RIDER_ASSIGNED: 'assigned',
		PICKED_UP: 'picked_up',
		ON_THE_WAY: 'in_transit',
		DELIVERED: 'delivered',
		CANCELLED: 'cancelled',
		REFUNDED: 'refunded'
	};

	onMount(() => {
		const sp = page.url.searchParams;
		const next = new URLSearchParams();
		next.set('type', sp.get('kind') || 'order');

		const rawStatus = (sp.get('status') || '').toUpperCase();
		if (rawStatus && rawStatus !== 'ALL' && STATUS_MAP[rawStatus]) {
			next.set('status', STATUS_MAP[rawStatus]);
		}
		const search = sp.get('search') || sp.get('q') || '';
		if (search.trim()) next.set('q', search.trim());

		for (const key of ['merchant_id', 'payment_method', 'payment_status', 'date_from', 'date_to']) {
			const val = sp.get(key);
			if (val && val.toUpperCase() !== 'ALL') next.set(key, val);
		}

		void goto(`/admin/bookings?${next.toString()}`, { replaceState: true });
	});
</script>

<div class="py-16 text-center text-xs text-muted-foreground">Redirecting to Orders &amp; Bookings Hub…</div>
