<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { toast } from 'svelte-sonner';
	import { MapPin, Plus, Trash2, RefreshCw } from 'lucide-svelte';

	interface ZoneRow { id: string; city_name: string; name: string; type: string; is_active: boolean; }
	let zones = $state<ZoneRow[]>([]);
	let loading = $state(true);
	let name = $state('');
	let type = $state('area');
	let adding = $state(false);

	async function loadZones() {
		loading = true;
		try {
			const res = await api.get<ZoneRow[]>('/admin/zones');
			if (res.success && Array.isArray(res.data)) zones = res.data;
		} finally {
			loading = false;
		}
	}

	async function addZone() {
		if (!name.trim()) return;
		adding = true;
		try {
			const res = await api.post('/admin/zones', { name: name.trim(), type, is_active: true });
			if (res.success) {
				toast.success('নতুন জোন যুক্ত হয়েছে!');
				name = '';
				await loadZones();
			} else toast.error(res.error || 'জোন তৈরি করা যায়নি');
		} finally {
			adding = false;
		}
	}

	async function toggleZone(z: ZoneRow) {
		const res = await api.put(`/admin/zones/${z.id}`, { is_active: !z.is_active });
		if (res.success) {
			z.is_active = !z.is_active;
			toast.success(`${z.name} স্ট্যাটাস আপডেট হয়েছে`);
		}
	}

	async function removeZone(id: string) {
		if (!confirm('জোনটি মুছতে চান?')) return;
		const res = await api.delete(`/admin/zones/${id}`);
		if (res.success) {
			zones = zones.filter((z) => z.id !== id);
			toast.success('জোন মুছে ফেলা হয়েছে');
		} else toast.error(res.error || 'ব্যবহৃত জোন মুছা যায়নি');
	}

	onMount(loadZones);
</script>

<svelte:head><title>জিও জোন ম্যানেজার | KAZI Admin</title></svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div class="flex items-center justify-between flex-wrap gap-3">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><MapPin class="w-6 h-6 text-[#5B4DFF]" /> সার্ভিস জোন ও এরিয়া ম্যানেজার</h1>
			<p class="text-xs text-slate-500 mt-1">ডেলিভারি কভারেজ জোন যোগ, সক্রিয় ও নিষ্ক্রিয় করুন</p>
		</div>
		<Button variant="outline" size="sm" onclick={loadZones} class="rounded-xl text-xs cursor-pointer"><RefreshCw class="w-3.5 h-3.5 mr-1 {loading ? 'animate-spin' : ''}" /> রিফ্রেশ</Button>
	</div>

	<Card class="rounded-2xl border-violet-200 bg-violet-50/30">
		<CardContent class="p-4 flex flex-wrap gap-2">
			<input bind:value={name} placeholder="নতুন জোনের নাম (যেমন: বনানী, উত্তরা সেক্টর ৭)" class="flex-1 min-w-[200px] h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm" />
			<select bind:value={type} class="h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm">
				<option value="area">Area (এলাকা)</option>
				<option value="district">District (জেলা)</option>
				<option value="micro_zone">Micro Zone (মাইক্রো জোন)</option>
				<option value="delivery_hex">Delivery Hex (হেক্স জোন)</option>
			</select>
			<Button onclick={addZone} disabled={adding} class="h-10 rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer"><Plus class="w-4 h-4 mr-1" /> জোন যোগ করুন</Button>
		</CardContent>
	</Card>

	<div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
		{#each zones as z}
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-4 flex items-center justify-between gap-2">
					<div>
						<h3 class="font-bold text-sm text-slate-900">{z.name}</h3>
						<div class="flex items-center gap-1.5 mt-1">
							<Badge variant="outline" class="text-[10px]">{z.city_name}</Badge>
							<Badge class="bg-violet-50 text-[#5B4DFF] text-[10px]">{z.type}</Badge>
						</div>
					</div>
					<div class="flex items-center gap-2">
						<Switch checked={z.is_active} onCheckedChange={() => toggleZone(z)} />
						<button type="button" onclick={() => removeZone(z.id)} class="p-1.5 text-rose-500 hover:bg-rose-50 rounded-lg cursor-pointer"><Trash2 class="w-4 h-4" /></button>
					</div>
				</CardContent>
			</Card>
		{/each}
	</div>
</div>
