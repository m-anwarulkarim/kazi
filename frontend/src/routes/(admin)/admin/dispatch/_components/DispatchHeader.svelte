<script lang="ts">
	import { dispatchAccess } from '../_lib/access.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Bike, RefreshCw, Car, Package, Clock, Map as MapIcon, MapPin, ChevronUp, ChevronDown, ShieldAlert, GitBranch } from 'lucide-svelte';
	import { goto } from '$app/navigation';
	import LiveIndicator from './LiveIndicator.svelte';
	import { i18n, t} from '$lib/i18n/index.svelte.js';

	let isBn = $derived(i18n.isBangla);

	let {
		refreshing,
		autoRefresh,
		showMapPanel = $bindable(),
		failed,
		hidden,
		lastUpdated,
		errorMessage,
		onbook,
		onrefresh,
		onautorefresh
	}: {
		refreshing: boolean;
		autoRefresh: boolean;
		showMapPanel: boolean;
		failed: boolean;
		hidden: boolean;
		lastUpdated: number | null;
		errorMessage: string;
		onbook: (mode: 'ride' | 'parcel') => void;
		onrefresh: () => void;
		onautorefresh: (on: boolean) => void;
	} = $props();
</script>

<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 pb-4 border-b border-border">
	<div>
		<h1 class="text-2xl lg:text-3xl font-black text-foreground tracking-tight flex items-center gap-2.5">
			<Bike class="w-7 h-7 text-primary" />
			<span>{t('admin_dispatch_control_center')}</span>
		</h1>
		<p class="text-xs sm:text-sm text-muted-foreground mt-1">
			{t('food_orders_passenger_rides_parcels_1click_automan')}
		</p>
		<div class="mt-2"><LiveIndicator {failed} {hidden} {autoRefresh} {lastUpdated} {errorMessage} onretry={onrefresh} /></div>
	</div>

	<div class="flex items-center gap-2 flex-wrap">
		{#if dispatchAccess.write}
		<Button onclick={() => onbook('ride')} class="rounded-xl bg-primary hover:bg-primary/90 text-white text-xs font-black h-9 px-3.5 cursor-pointer shadow-sm" title={t('book_a_ride_by_phone_b')}>
			<Car class="w-4 h-4 mr-1.5" /> {t('book_ride')}
		</Button>
		{/if}
		{#if dispatchAccess.write}
		<Button
			onclick={() => onbook('parcel')}
			variant="outline"
			class="rounded-xl border-primary/50 text-primary dark:border-primary/60 bg-card text-xs font-black h-9 px-3.5 cursor-pointer"
			title={t('book_a_parcel_by_phone_p')}
		>
			<Package class="w-4 h-4 mr-1.5" /> {t('book_parcel')}
		</Button>
		{/if}
		{#if dispatchAccess.admin}
			<Button variant="outline" size="sm" href="/admin/dispatch/dispatchers" class="rounded-xl text-xs font-bold h-9">
				{t('ui_dispatchers')}
			</Button>
		{/if}
		<Button
			variant="outline"
			size="sm"
			href="/admin/fleet/live-map"
			class="rounded-xl text-xs font-bold h-9 cursor-pointer"
			title="Open Live Fleet Map (2-click Rider Placement & Route Chaining)"
		>
			<MapPin class="w-3.5 h-3.5 mr-1.5 text-[#5B4DFF]" />
			Live Fleet Map
		</Button>
		<Button
			variant="outline"
			size="sm"
			href="/admin/zones"
			class="rounded-xl text-xs font-bold h-9 cursor-pointer"
			title="Open Visual Zone Studio (Draw polygons & pinpoint riders)"
		>
			<MapIcon class="w-3.5 h-3.5 mr-1.5 text-emerald-600" />
			Zone Studio
		</Button>
		{#if dispatchAccess.admin}
		<Button
			variant="outline"
			size="sm"
			onclick={() => goto('/admin/dispatch/zones')}
			class="rounded-xl text-xs font-bold h-9 cursor-pointer border-indigo-200 text-indigo-700 hover:bg-indigo-50 dark:border-indigo-800 dark:text-indigo-300 dark:hover:bg-indigo-950/60"
			title="Configure Smart Dispatch Cascade, Surge Assist & Vehicle Rules"
		>
			<GitBranch class="w-3.5 h-3.5 mr-1.5" />
			Surge & Dispatch Rules
		</Button>
		{/if}
		<Button
			variant="outline"
			size="sm"
			onclick={() => (showMapPanel = !showMapPanel)}
			aria-pressed={showMapPanel}
			class="rounded-xl text-xs font-bold h-9 cursor-pointer {showMapPanel
				? 'border-primary/50 text-primary bg-primary/5 dark:border-primary/60'
				: ''}"
		>
			<MapIcon class="w-3.5 h-3.5 mr-1.5" />
			{t('map_fleet')}
			{#if showMapPanel}<ChevronUp class="w-3.5 h-3.5 ml-1" />{:else}<ChevronDown class="w-3.5 h-3.5 ml-1" />{/if}
		</Button>
		<Button
			variant="outline"
			size="sm"
			onclick={() => onautorefresh(!autoRefresh)}
			aria-pressed={autoRefresh}
			class="rounded-xl text-xs h-9 cursor-pointer"
		>
			<Clock class="w-3.5 h-3.5 mr-1.5" /> {t('auto')}: {autoRefresh ? (t('on')) : t('off')}
		</Button>
		<Button
			variant="outline"
			size="icon"
			onclick={onrefresh}
			disabled={refreshing}
			class="h-9 w-9 rounded-xl cursor-pointer"
			aria-label={t('refresh_data_r')}
			title={t('refresh_r')}
		>
			<RefreshCw class="w-4 h-4 {refreshing ? 'animate-spin' : ''}" />
		</Button>
	</div>
</div>
