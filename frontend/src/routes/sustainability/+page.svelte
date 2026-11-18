<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Leaf, Recycle, Clock, Sparkles } from 'lucide-svelte';

	let profile = $state<any>(null);
	let offers = $state<any[]>([]);

	async function loadData() {
		try {
			const res = await api.get('/verticals/sustainability');
			if (res.success && res.data) {
				profile = res.data;
				offers = res.data.surplus_offers || [];
				return;
			}
		} catch {
			// fallback public offers
		}
		const pub = await api.get<any[]>('/verticals/sustainability/offers');
		if (pub.success && Array.isArray(pub.data)) offers = pub.data;
	}

	async function rescueBag(id: string) {
		try {
			const res = await api.post(`/verticals/sustainability/rescue/${id}`, {});
			if (res.success) {
				toast.success('সারপ্লাস ফুড রেসকিউ ব্যাগ রিজার্ভ হয়েছে! খাদ্য অপচয় রোধে ধন্যবাদ 🌱');
				await loadData();
			} else toast.error(res.error || 'রিজার্ভ করতে লগইন করুন');
		} catch {
			toast.error('রিজার্ভ করতে অনুগ্রহ করে লগইন করুন');
		}
	}

	onMount(loadData);
</script>

<svelte:head><title>সাসটেইনেবিলিটি ও ফুড রেসকিউ | KAZI</title></svelte:head>

<div class="max-w-6xl mx-auto px-4 py-8 space-y-6">
	<div class="rounded-3xl bg-gradient-to-r from-emerald-600 via-teal-600 to-green-600 text-white p-8 shadow-lg">
		<Badge class="bg-white/20 text-white border-white/30 mb-2"><Leaf class="w-3.5 h-3.5 mr-1" /> KAZI GREEN INITIATIVE</Badge>
		<h1 class="text-3xl font-black">কার্বন রিসিট ও সারপ্লাস ফুড রেসকিউ</h1>
		<p class="text-sm text-white/90 mt-1">৫০–৬০% ছাড়ে রেস্তোরাঁর বাড়তি তাজা খাবার রেসকিউ করুন এবং কার্বন নিঃসরণ কমান</p>
	</div>

	{#if profile}
		<div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
			<Card class="rounded-2xl border-emerald-200"><CardContent class="p-4"><p class="text-xs text-slate-500">আপনার ইকো-ক্রেডিট</p><p class="text-2xl font-black text-emerald-600">{profile.eco_credits} pts</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">কার্বন ফুটপ্রিন্ট ট্র্যাকড</p><p class="text-2xl font-black text-slate-900">{(profile.carbon_kg || 0).toFixed(2)} kg CO₂</p></CardContent></Card>
			<Card class="rounded-2xl"><CardContent class="p-4"><p class="text-xs text-slate-500">বৃক্ষরোপণ সমতুল্য</p><p class="text-2xl font-black text-teal-600">{(profile.trees_equivalent || 0).toFixed(1)} টি গাছ</p></CardContent></Card>
		</div>
	{/if}

	<div class="space-y-4">
		<h2 class="text-lg font-black text-slate-900 dark:text-white flex items-center gap-2"><Recycle class="w-5 h-5 text-emerald-600" /> আজকের সারপ্লাস ফুড রেসকিউ ব্যাগ ({offers.length})</h2>
		<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
			{#each offers as off}
				<Card class="rounded-2xl border-emerald-200/80">
					<CardContent class="p-5 space-y-3">
						<div class="flex items-start justify-between gap-2">
							<div>
								<Badge class="bg-emerald-100 text-emerald-700 text-[10px] mb-1">-{off.co2_saved_kg} kg CO₂ সাশ্রয়</Badge>
								<h3 class="font-bold text-sm text-slate-900 dark:text-white">{off.title}</h3>
								<p class="text-xs text-slate-500">{off.merchant_name}</p>
							</div>
							<div class="text-right">
								<div class="text-xs line-through text-slate-400">৳{(off.original_price / 100).toFixed(0)}</div>
								<div class="text-lg font-black text-emerald-600 font-mono">৳{(off.rescue_price / 100).toFixed(0)}</div>
							</div>
						</div>
						<div class="flex items-center justify-between text-[11px] text-slate-500">
							<span class="flex items-center gap-1"><Clock class="w-3.5 h-3.5" /> {off.pickup_window}</span>
							<span class="font-bold text-rose-600">বাকি {off.quantity_left} টি</span>
						</div>
						<Button onclick={() => rescueBag(off.id)} class="w-full rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
							<Sparkles class="w-3.5 h-3.5 mr-1" /> রেসকিউ ব্যাগ রিজার্ভ করুন
						</Button>
					</CardContent>
				</Card>
			{/each}
		</div>
	</div>
</div>
