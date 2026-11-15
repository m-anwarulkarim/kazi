<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { toast } from 'svelte-sonner';
	import {
		MapPin,
		Bike,
		Navigation,
		RefreshCw,
		CheckCircle2,
		Radio,
		Star,
		Activity
	} from 'lucide-svelte';

	interface RiderItem {
		id: number;
		user_id: number;
		vehicle_type: string;
		vehicle_number: string;
		is_online: boolean;
		is_busy: boolean;
		current_lat: number;
		current_lng: number;
		rating: number;
		total_trips: number;
	}

	let loading = $state(true);
	let riders = $state<RiderItem[]>([]);

	async function loadFleet() {
		try {
			loading = true;
			const res = await api.get<RiderItem[]>('/admin/fleet/riders');
			if (res.success && res.data) {
				riders = res.data;
			}
		} catch (err) {
			toast.error('রাইডার ডাটা লোড করতে সমস্যা হয়েছে');
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		loadFleet();
	});
</script>

<svelte:head>
	<title>লাইভ ফ্লিট ম্যাপ | KAZI SuperApp Admin</title>
</svelte:head>

<div class="space-y-6 max-w-7xl mx-auto">
	<!-- Page Header -->
	<div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 border-b border-slate-200/80">
		<div>
			<h1 class="text-2xl lg:text-3xl font-bold text-slate-900 tracking-tight flex items-center gap-2.5">
				<MapPin class="w-7 h-7 text-[#5B4DFF]" />
				<span>লাইভ ফ্লিট জিপিএস ট্র্যাকিং (Fleet Live Map)</span>
			</h1>
			<p class="text-sm text-slate-500 mt-1">
				Redis GEO এবং পোস্টজিআইএস সমন্বিত রিয়েলটাইম রাইডার অবস্থান ও ট্রিপ মনিটরিং
			</p>
		</div>

		<div class="flex items-center gap-2">
			<Badge class="bg-violet-50 text-[#5B4DFF] border-violet-200 text-xs font-semibold px-3 py-1">
				Redis GEO Active
			</Badge>
			<Button
				variant="outline"
				size="icon"
				class="h-10 w-10 rounded-xl border-slate-200 hover:bg-slate-50"
				onclick={loadFleet}
				disabled={loading}
			>
				<RefreshCw class="w-4 h-4 {loading ? 'animate-spin' : ''}" />
			</Button>
		</div>
	</div>

	<!-- Interactive Map Simulator View -->
	<div class="relative bg-slate-900 rounded-3xl h-96 overflow-hidden shadow-xs border border-slate-200/80 flex items-center justify-center p-6">
		<!-- Stylized Dhaka City Map Grid SVG Background -->
		<svg class="absolute inset-0 w-full h-full opacity-20" xmlns="http://www.w3.org/2000/svg">
			<defs>
				<pattern id="grid" width="40" height="40" patternUnits="userSpaceOnUse">
					<path d="M 40 0 L 0 0 0 40" fill="none" stroke="#5B4DFF" stroke-width="1"/>
				</pattern>
			</defs>
			<rect width="100%" height="100%" fill="url(#grid)" />
		</svg>

		<!-- Simulated GPS Ping Markers -->
		<div class="absolute inset-0 p-8 flex flex-wrap items-center justify-around pointer-events-none">
			{#each riders as rider, idx}
				<div class="pointer-events-auto flex flex-col items-center group cursor-pointer">
					<div class="relative">
						<span class="absolute -inset-1 rounded-full bg-[#5B4DFF]/40 animate-ping"></span>
						<div class="relative w-10 h-10 rounded-full bg-[#5B4DFF] text-white flex items-center justify-center shadow-lg border-2 border-white">
							<Bike class="w-5 h-5" />
						</div>
					</div>
					<div class="mt-2 bg-white/95 backdrop-blur-xs text-slate-800 text-[11px] font-bold px-2.5 py-1 rounded-xl shadow-md border border-slate-200/80 whitespace-nowrap">
						রাইডার #{rider.id} ({rider.is_busy ? 'অর্ডারে ব্যস্ত' : 'অনলাইন'})
					</div>
				</div>
			{/each}
		</div>

		<div class="absolute bottom-6 left-6 z-10 bg-white/90 backdrop-blur-md p-4 rounded-2xl border border-slate-200/80 text-slate-800 max-w-sm shadow-sm">
			<div class="flex items-center gap-2 text-xs font-bold text-emerald-600">
				<Radio class="w-4 h-4 animate-pulse" />
				<span>ঢাকা মেট্রো লাইভ জিপিএস ফিড</span>
			</div>
			<div class="text-[11px] text-slate-500 mt-1">
				ধানমন্ডি, গুলশান ও বনানী ক্লাস্টারে {riders.length} জন সক্রিয় রাইডার কানেক্টেড।
			</div>
		</div>
	</div>

	<!-- Riders Fleet Roster Table -->
	<Card class="rounded-2xl border-slate-200/80 shadow-xs bg-white overflow-hidden">
		<CardHeader class="p-6 border-b border-slate-100">
			<CardTitle class="text-base font-bold text-slate-900">
				রাইডার ফ্লিট রোস্টার ও অবস্থা
			</CardTitle>
		</CardHeader>
		<div class="overflow-x-auto">
			<Table.Root>
				<Table.Header class="bg-slate-50/70 border-b border-slate-100">
					<Table.Row>
						<Table.Head class="font-bold text-slate-700 text-xs">রাইডার আইডি</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">যানবাহন টাইপ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">রেটিং</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">সম্পন্ন ট্রিপ</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs">ডিউটি স্ট্যাটাস</Table.Head>
						<Table.Head class="font-bold text-slate-700 text-xs text-right">লাইভ কোঅর্ডিনেটস</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body>
					{#if riders.length > 0}
						{#each riders as rider}
							<Table.Row class="hover:bg-slate-50/50">
								<Table.Cell class="font-bold text-slate-900 text-xs">
									রাইডার #{rider.id}
								</Table.Cell>

								<Table.Cell class="text-xs text-slate-700 font-medium">
									{rider.vehicle_type} ({rider.vehicle_number || 'ঢাকা মেট্রো-ল-২১-৩৪৩৪'})
								</Table.Cell>

								<Table.Cell class="text-xs font-bold text-amber-600">
									<span class="inline-flex items-center gap-1">
										<Star class="w-3 h-3 fill-amber-500 text-amber-500" />
										<span>{rider.rating}</span>
									</span>
								</Table.Cell>

								<Table.Cell class="text-xs font-semibold text-slate-800">
									{rider.total_trips} টি ট্রিপ
								</Table.Cell>

								<Table.Cell>
									<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-[11px] font-semibold border {rider.is_busy ? 'bg-amber-50 text-amber-700 border-amber-200' : 'bg-emerald-50 text-emerald-700 border-emerald-200'}">
										<span class="w-1.5 h-1.5 rounded-full {rider.is_busy ? 'bg-amber-500' : 'bg-emerald-500'}"></span>
										<span>{rider.is_busy ? 'অর্ডার অন দ্য ওয়ে' : 'ফ্রি / অপেক্ষমাণ'}</span>
									</span>
								</Table.Cell>

								<Table.Cell class="text-right font-mono text-[11px] text-slate-500">
									{rider.current_lat || '23.7461'}, {rider.current_lng || '90.3742'}
								</Table.Cell>
							</Table.Row>
						{/each}
					{:else}
						<Table.Row>
							<Table.Cell colspan={6} class="text-center py-12 text-slate-400 text-xs">
								কোনো রাইডার পাওয়া যায়নি
							</Table.Cell>
						</Table.Row>
					{/if}
				</Table.Body>
			</Table.Root>
		</div>
	</Card>
</div>
