<script lang="ts">
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { CheckCircle2, Megaphone, Target, Sparkles } from 'lucide-svelte';

	let { currentStep }: { currentStep: 1 | 2 | 3 } = $props();
	let isBn = $derived(i18n.isBangla);

	const steps = $derived([
		{
			num: 1,
			title: isBn ? '১. ক্যাম্পেইন (Campaign)' : '1. Campaign',
			desc: isBn ? 'লক্ষ্য ও বাজেট' : 'Objective & Budget',
			icon: Megaphone
		},
		{
			num: 2,
			title: isBn ? '২. অ্যাড সেট (Ad Set)' : '2. Ad Set',
			desc: isBn ? 'টার্গেটিং ও প্লেসমেন্ট' : 'Targeting & Placements',
			icon: Target
		},
		{
			num: 3,
			title: isBn ? '৩. অ্যাড ক্রিয়েটিভ (Ad)' : '3. Ad Creative',
			desc: isBn ? 'AI ৬-স্টাইল অপটিমাইজার' : 'AI 6-Style Optimizer',
			icon: Sparkles
		}
	]);
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white p-4 shadow-2xs">
	<div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
		{#each steps as step}
			{@const isDone = currentStep > step.num}
			{@const isActive = currentStep === step.num}
			<div
				class="flex items-center gap-3 p-3 rounded-xl border transition-all {isActive
					? 'border-[#5B4DFF] bg-[#5B4DFF]/[0.05]'
					: isDone
						? 'border-emerald-200 bg-emerald-50/70'
						: 'border-slate-100 bg-slate-50/60 opacity-60'}"
			>
				<div
					class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 {isActive
						? 'bg-[#5B4DFF] text-white'
						: isDone
							? 'bg-emerald-500 text-white'
							: 'bg-slate-200 text-slate-500'}"
				>
					{#if isDone}
						<CheckCircle2 class="w-4 h-4" />
					{:else}
						<step.icon class="w-4 h-4" />
					{/if}
				</div>
				<div class="min-w-0">
					<div class="text-xs font-black text-slate-900 truncate">{step.title}</div>
					<div class="text-[11px] text-slate-500 truncate">{step.desc}</div>
				</div>
			</div>
		{/each}
	</div>
</div>
