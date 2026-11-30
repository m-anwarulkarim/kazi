<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { MapPinned, Loader2, Users, Navigation } from 'lucide-svelte';
	import type { ReturnPoint } from '../_lib/types';

	let points = $state<ReturnPoint[]>([]);
	let loading = $state(true);

	const bn = $derived(i18n.isBangla);

	async function loadPoints() {
		try {
			loading = true;
			const res = await api.get<ReturnPoint[]>('/logistics/return-points');
			if (res.success && Array.isArray(res.data)) {
				points = res.data;
			}
		} catch (err) {
			console.error('Failed to load return points:', err);
		} finally {
			loading = false;
		}
	}

	function openInMaps(lat: number, lng: number, name: string) {
		const url = `https://www.google.com/maps/dir/?api=1&destination=${lat},${lng}&travelmode=driving`;
		window.open(url, '_blank');
		toast.info(bn ? `${name} এর দিকনির্দেশনা খোলা হচ্ছে` : `Opening directions to ${name}`);
	}

	onMount(loadPoints);
</script>

<div class="space-y-5 max-w-3xl">
	<div>
		<h1 class="text-lg font-black text-slate-900 tracking-tight">
			{bn ? 'রিটার্ন পয়েন্টসমূহ' : 'Return Points'}
		</h1>
		<p class="text-xs text-slate-500 mt-0.5">
			{bn ? 'ডেলিভারি শেষে এখানে ফিরে আসুন' : 'Return here after completing deliveries'}
		</p>
	</div>

	{#if loading}
		<div class="flex items-center justify-center py-16">
			<Loader2 class="w-6 h-6 text-[#5B4DFF] animate-spin" />
		</div>
	{:else if points.length === 0}
		<div class="flex flex-col items-center justify-center py-16 text-center">
			<div class="w-14 h-14 rounded-2xl bg-slate-100 flex items-center justify-center mb-3">
				<MapPinned class="w-6 h-6 text-slate-400" />
			</div>
			<p class="text-sm font-bold text-slate-700">{bn ? 'কোনো রিটার্ন পয়েন্ট নেই' : 'No return points available'}</p>
			<p class="text-xs text-slate-500 mt-1 max-w-xs">
				{bn ? 'আপনার জোনে এখনো কোনো রিটার্ন পয়েন্ট সেট করা হয়নি' : 'No return points configured for your zone yet'}
			</p>
		</div>
	{:else}
		<div class="space-y-2.5">
			{#each points as point (point.id)}
				<div class="p-4 rounded-2xl bg-white border border-slate-200/80 shadow-xs hover:border-slate-300 transition-colors">
					<div class="flex items-start gap-3">
						<div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0
							{point.current_drivers >= point.capacity ? 'bg-rose-50 text-rose-500' : 'bg-emerald-50 text-emerald-600'}">
							<MapPinned class="w-[18px] h-[18px]" />
						</div>

						<div class="flex-1 min-w-0">
							<p class="text-sm font-bold text-slate-800">
								{bn && point.name_bn ? point.name_bn : point.name}
							</p>
							<p class="text-[11px] text-slate-500 mt-0.5">
								{point.zone_name}
							</p>

							<div class="flex items-center gap-3 mt-2">
								<span class="inline-flex items-center gap-1 text-[11px] font-semibold
									{point.current_drivers >= point.capacity ? 'text-rose-600' : 'text-emerald-600'}">
									<Users class="w-3 h-3" />
									{point.current_drivers}/{point.capacity}
									{bn ? ' জন ড্রাইভার' : ' drivers'}
								</span>

								{#if point.current_drivers >= point.capacity}
									<span class="text-[10px] font-bold text-rose-500 bg-rose-50 px-2 py-0.5 rounded-full">
										{bn ? 'পূর্ণ' : 'FULL'}
									</span>
								{:else}
									<span class="text-[10px] font-bold text-emerald-600 bg-emerald-50 px-2 py-0.5 rounded-full">
										{bn ? 'খালি আছে' : 'OPEN'}
									</span>
								{/if}
							</div>
						</div>

						<button
							type="button"
							onclick={() => openInMaps(point.lat, point.lng, point.name)}
							class="p-2.5 rounded-xl bg-[#5B4DFF]/10 hover:bg-[#5B4DFF]/20 text-[#5B4DFF] transition-colors shrink-0"
						>
							<Navigation class="w-4 h-4" />
						</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>
