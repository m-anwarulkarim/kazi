<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { FlaskConical, Plus, Pause, Play } from 'lucide-svelte';
	import { i18n } from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);

	let experiments = $state<any[]>([]);
	let name = $state('');
	let description = $state('');

	async function loadExp() {
		const res = await api.get<any[]>('/admin/experiments');
		if (res.success && Array.isArray(res.data)) experiments = res.data;
	}

	async function createExp() {
		if (!name.trim()) return;
		const res = await api.post('/admin/experiments', {
			name: name.trim(),
			description: description.trim(),
			type: 'ab_test'
		});
		if (res.success) {
			toast.success(isBn ? 'নতুন A/B এক্সপেরিমেন্ট চালু হয়েছে!' : 'New A/B experiment launched!');
			name = '';
			description = '';
			await loadExp();
		}
	}

	async function toggleExp(e: any) {
		const next = e.status === 'running' ? 'paused' : 'running';
		const res = await api.put(`/admin/experiments/${e.id}`, { status: next });
		if (res.success) {
			e.status = next;
			toast.success(
				isBn
					? `এক্সপেরিমেন্ট ${next === 'running' ? 'চালু' : 'পজ'} হয়েছে`
					: `Experiment is now ${next}`
			);
		}
	}

	onMount(loadExp);
</script>

<svelte:head>
	<title>{isBn ? 'A/B এক্সপেরিমেন্ট' : 'A/B Experiments'} | KAZI Admin</title>
</svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
			<FlaskConical class="w-6 h-6 text-[#5B4DFF]" />
			{isBn ? 'জিও A/B টেস্টিং ও এক্সপেরিমেন্ট' : 'Geo A/B Testing & Experiments'}
		</h1>
		<p class="text-xs text-slate-500 mt-1">
			{isBn
				? 'ডেলিভারি ফি, চেকআউট ফ্লো ও প্রমোশনের কনভার্শন টেস্ট পরিচালনা করুন'
				: 'Run conversion experiments on delivery fees, checkout flows, and promotions'}
		</p>
	</div>

	<Card class="rounded-2xl border-violet-200 bg-violet-50/30">
		<CardContent class="p-4 flex flex-wrap gap-2">
			<input
				bind:value={name}
				placeholder={isBn ? 'এক্সপেরিমেন্টের নাম (যেমন: Free Delivery Banner Test)' : 'Experiment name (e.g. Free Delivery Banner Test)'}
				class="flex-1 min-w-[200px] h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
			/>
			<input
				bind:value={description}
				placeholder={isBn ? 'সংক্ষিপ্ত বিবরণ' : 'Short description'}
				class="flex-1 min-w-[200px] h-10 px-3 rounded-xl border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/30"
			/>
			<Button
				onclick={createExp}
				class="h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#4d3ee0] text-white text-xs font-bold cursor-pointer"
			>
				<Plus class="w-4 h-4 mr-1" />
				{isBn ? 'চালু করুন' : 'Launch'}
			</Button>
		</CardContent>
	</Card>

	<div class="space-y-3">
		{#each experiments as exp}
			<Card class="rounded-2xl border-slate-200/80 shadow-xs">
				<CardContent class="p-4 flex items-center justify-between gap-3">
					<div>
						<div class="flex items-center gap-2">
							<h3 class="font-bold text-sm text-slate-900">{exp.name}</h3>
							<Badge class={exp.status === 'running' ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'}>
								{exp.status === 'running' ? (isBn ? 'চলমান' : 'Running') : (isBn ? 'পজ' : 'Paused')}
							</Badge>
						</div>
						<p class="text-xs text-slate-500 mt-0.5">{exp.description || (isBn ? 'কন্ট্রোল (৫০%) বনাম ভ্যারিয়েন্ট A (৫০%)' : 'Control (50%) vs Variant A (50%)')}</p>
					</div>
					<Button
						size="sm"
						variant="outline"
						onclick={() => toggleExp(exp)}
						class="rounded-xl text-xs cursor-pointer border-slate-200"
					>
						{#if exp.status === 'running'}
							<Pause class="w-3.5 h-3.5 mr-1" />
							{isBn ? 'পজ' : 'Pause'}
						{:else}
							<Play class="w-3.5 h-3.5 mr-1" />
							{isBn ? 'চালু' : 'Start'}
						{/if}
					</Button>
				</CardContent>
			</Card>
		{/each}
	</div>
</div>