<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { FlaskConical, Plus, Pause, Play } from 'lucide-svelte';

	let experiments = $state<any[]>([]);
	let name = $state('');
	let description = $state('');

	async function loadExp() {
		const res = await api.get<any[]>('/admin/experiments');
		if (res.success && Array.isArray(res.data)) experiments = res.data;
	}

	async function createExp() {
		if (!name.trim()) return;
		const res = await api.post('/admin/experiments', { name: name.trim(), description: description.trim(), type: 'ab_test' });
		if (res.success) {
			toast.success('নতুন A/B এক্সপেরিমেন্ট চালু হয়েছে!');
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
			toast.success(`এক্সপেরিমেন্ট ${next} হয়েছে`);
		}
	}

	onMount(loadExp);
</script>

<svelte:head><title>A/B এক্সপেরিমেন্ট | KAZI Admin</title></svelte:head>

<div class="max-w-5xl mx-auto space-y-6">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2"><FlaskConical class="w-6 h-6 text-[#5B4DFF]" /> জিও A/B টেস্টিং ও এক্সপেরিমেন্ট</h1>
		<p class="text-xs text-slate-500 mt-1">ডেলিভারি ফি, চেকআউট ফ্লো ও প্রমোশনের কনভার্শন টেস্ট পরিচালনা করুন</p>
	</div>

	<Card class="rounded-2xl border-violet-200 bg-violet-50/30">
		<CardContent class="p-4 flex flex-wrap gap-2">
			<input bind:value={name} placeholder="এক্সপেরিমেন্টের নাম (যেমন: Free Delivery Banner Test)" class="flex-1 min-w-[200px] h-10 px-3 rounded-xl border bg-white text-sm" />
			<input bind:value={description} placeholder="সংক্ষিপ্ত বিবরণ" class="flex-1 min-w-[200px] h-10 px-3 rounded-xl border bg-white text-sm" />
			<Button onclick={createExp} class="h-10 rounded-xl bg-[#5B4DFF] text-white text-xs font-bold cursor-pointer"><Plus class="w-4 h-4 mr-1" /> চালু করুন</Button>
		</CardContent>
	</Card>

	<div class="space-y-3">
		{#each experiments as exp}
			<Card class="rounded-2xl border-slate-200/80">
				<CardContent class="p-4 flex items-center justify-between gap-3">
					<div>
						<div class="flex items-center gap-2">
							<h3 class="font-bold text-sm text-slate-900">{exp.name}</h3>
							<Badge class={exp.status === 'running' ? 'bg-emerald-100 text-emerald-700' : 'bg-slate-100 text-slate-600'}>{exp.status}</Badge>
						</div>
						<p class="text-xs text-slate-500 mt-0.5">{exp.description || 'Control (50%) vs Variant A (50%)'}</p>
					</div>
					<Button size="sm" variant="outline" onclick={() => toggleExp(exp)} class="rounded-xl text-xs cursor-pointer">
						{#if exp.status === 'running'}<Pause class="w-3.5 h-3.5 mr-1" /> পজ{:else}<Play class="w-3.5 h-3.5 mr-1" /> চালু{/if}
					</Button>
				</CardContent>
			</Card>
		{/each}
	</div>
</div>
