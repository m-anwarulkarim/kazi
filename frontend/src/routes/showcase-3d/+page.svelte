<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { cart } from '$lib/stores/cart.svelte';
	import { isFoodVertical } from '$lib/utils/food-vertical';
	import { i18n, formatPrice, t } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { Box, RotateCw, ShoppingBag, Sparkles, Maximize2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let products = $state<any[]>([]);
	let loading = $state(true);
	let selected = $state<any | null>(null);
	let rotateDeg = $state(18);
	let tiltDeg = $state(10);

	onMount(async () => {
		try {
			const res = await api.get<{ products: any[] }>('/showcase/3d');
			if (res.success && res.data?.products) {
				products = res.data.products;
				if (products.length > 0) selected = products[0];
			}
		} finally {
			loading = false;
		}
	});

	function addToCart(p: any) {
		const ok = cart.addItem(
			p.merchant_id,
			p.merchant_name || 'KAZI 3D Store',
			{ id: p.id, name: isBn && p.name_bn ? p.name_bn : p.name, price: Math.round((p.price || 0) / 100) },
			1,
			[],
			[],
			undefined,
			undefined,
			undefined,
			isFoodVertical(p.business_type || p.vertical)
		);
		if (ok) toast.success(t('ui_added_to_cart_4', { p0: p.name }));
	}
</script>

<svelte:head>
	<title>{t('ui_lbl_3d_ar_virtual_showroom_kazi')}</title>
	<script type="module" src="https://ajax.googleapis.com/ajax/libs/model-viewer/3.5.0/model-viewer.min.js"></script>
</svelte:head>

<div class="min-h-screen bg-slate-950 py-8 text-white">
	<div class="mx-auto max-w-6xl space-y-8 px-4 sm:px-6">
		<div class="flex flex-wrap items-center justify-between gap-4 rounded-3xl border border-white/10 bg-gradient-to-r from-indigo-950 via-slate-900 to-emerald-950 p-6">
			<div>
				<Badge class="border-cyan-400/30 bg-cyan-500/20 text-cyan-300">
					<Sparkles class="mr-1.5 h-3.5 w-3.5" /> Spatial Commerce • 3D & WebXR
				</Badge>
				<h1 class="mt-2 text-2xl font-black sm:text-3xl">
					{t('ui_interactive_3d_ar_product_menu_showroom')}
				</h1>
				<p class="mt-1 text-xs text-slate-300">
					{t('ui_inspect_products_in_360_interactive_perspe')}
				</p>
			</div>
			<a href="/ecosystem" class="rounded-xl bg-white/10 px-4 py-2 text-xs font-bold hover:bg-white/20">IoT & Lockers Hub</a>
		</div>

		{#if loading}
			<div class="h-80 animate-pulse rounded-3xl bg-slate-900"></div>
		{:else if selected}
			<div class="grid grid-cols-1 gap-6 lg:grid-cols-5">
				<!-- Interactive 3D Stage -->
				<div class="relative flex min-h-[380px] flex-col items-center justify-center overflow-hidden rounded-3xl border border-white/15 bg-gradient-to-b from-slate-900 to-black p-6 lg:col-span-3">
					{#if selected.model_3d_url}
						<model-viewer
							src={selected.model_3d_url}
							alt={selected.name}
							ar
							auto-rotate
							camera-controls
							class="h-80 w-full"
						></model-viewer>
					{:else}
						<div
							class="transition-transform duration-300 ease-out"
							style="transform: perspective(900px) rotateY({rotateDeg}deg) rotateX({tiltDeg}deg);"
						>
							<div class="relative overflow-hidden rounded-3xl border border-cyan-400/40 bg-slate-900 p-4 shadow-2xl shadow-cyan-500/20">
								{#if selected.image_url}
									<img src={selected.image_url} alt={selected.name} class="h-56 w-56 rounded-2xl object-cover sm:h-64 sm:w-64" />
								{:else}
									<div class="grid h-56 w-56 place-items-center rounded-2xl bg-gradient-to-br from-indigo-900 to-emerald-900">
										<Box class="h-20 w-20 text-cyan-300" />
									</div>
								{/if}
								<Badge class="mt-3 bg-cyan-500/20 text-cyan-300">360° Spatial Preview</Badge>
							</div>
						</div>

						<div class="mt-6 flex w-full max-w-xs items-center gap-3 text-xs text-slate-300">
							<RotateCw class="h-4 w-4 text-cyan-400" />
							<input type="range" min="-45" max="45" bind:value={rotateDeg} class="flex-1 accent-cyan-400" aria-label="Rotate 3D angle" />
							<span class="font-mono">{rotateDeg}°</span>
						</div>
					{/if}
				</div>

				<!-- Selected Product Details -->
				<div class="flex flex-col justify-between rounded-3xl border border-white/15 bg-slate-900 p-6 lg:col-span-2">
					<div>
						<p class="text-xs font-bold uppercase tracking-wider text-emerald-400">{selected.merchant_name}</p>
						<h2 class="mt-1 text-2xl font-black">{isBn && selected.name_bn ? selected.name_bn : selected.name}</h2>
						<p class="mt-3 text-3xl font-black text-emerald-400">{formatPrice(Math.round((selected.price || 0) / 100))}</p>
						<p class="mt-3 text-xs text-slate-400">
							{t('ui_supports_360_spatial_rotation_and_webxr_ar')}
						</p>
					</div>

					<div class="mt-6 space-y-3">
						<Button class="w-full bg-emerald-500 py-6 text-sm font-black text-slate-950 hover:bg-emerald-400" onclick={() => addToCart(selected)}>
							<ShoppingBag class="mr-2 h-4 w-4" /> {t('add_to_cart')}
						</Button>
					</div>
				</div>
			</div>

			<!-- Catalog Selector -->
			<div class="grid grid-cols-2 gap-3 sm:grid-cols-4 lg:grid-cols-6">
				{#each products as p (p.id)}
					<button
						type="button"
						onclick={() => (selected = p)}
						class="rounded-2xl border p-3 text-left transition {selected?.id === p.id ? 'border-cyan-400 bg-cyan-950/40' : 'border-white/10 bg-slate-900 hover:bg-slate-800'}"
					>
						<p class="truncate text-xs font-bold text-white">{isBn && p.name_bn ? p.name_bn : p.name}</p>
						<p class="mt-1 text-xs font-extrabold text-emerald-400">{formatPrice(Math.round((p.price || 0) / 100))}</p>
					</button>
				{/each}
			</div>
		{/if}
	</div>
</div>
