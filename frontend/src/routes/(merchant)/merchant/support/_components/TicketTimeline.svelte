<script lang="ts">
	import {
		Clock,
		UserCheck,
		Search,
		CheckCircle2,
		ChevronDown,
		ChevronUp,
		History
	} from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	let {
		status = 'open',
		createdAt = '',
		updatedAt = '',
		resolvedAt = ''
	}: {
		status: string;
		createdAt?: string;
		updatedAt?: string;
		resolvedAt?: string;
	} = $props();

	let showHistory = $state(false);

	// Status progression logic
	// 0: open (pending)
	// 1: waiting / assigned
	// 2: in_progress (in review)
	// 3: resolved / closed (solved)
	let currentStep = $derived.by(() => {
		switch (status) {
			case 'open':
				return 0;
			case 'waiting':
				return 1;
			case 'in_progress':
				return 2;
			case 'resolved':
			case 'closed':
				return 3;
			default:
				return 0;
		}
	});

	const steps = [
		{
			id: 0,
			key: 'open',
			titleEn: 'Pending',
			titleBn: 'জমা হয়েছে',
			icon: Clock,
			descEn: 'Ticket received by system',
			descBn: 'টিকেট সিস্টেমে গৃহীত হয়েছে'
		},
		{
			id: 1,
			key: 'waiting',
			titleEn: 'Assigned',
			titleBn: 'এজেন্ট নিযুক্ত',
			icon: UserCheck,
			descEn: 'Assigned to support executive',
			descBn: 'সাপোর্ট এক্সিকিউটিভকে দায়িত্ব দেওয়া হয়েছে'
		},
		{
			id: 2,
			key: 'in_progress',
			titleEn: 'In Review',
			titleBn: 'তদন্তাধীন',
			icon: Search,
			descEn: 'Investigating & resolving issue',
			descBn: 'সমস্যা তদন্ত ও সমাধানের কাজ চলছে'
		},
		{
			id: 3,
			key: 'resolved',
			titleEn: 'Solved',
			titleBn: 'সমাধান সম্পন্ন',
			icon: CheckCircle2,
			descEn: 'Issue resolved & verified',
			descBn: 'টিকেট সমাধান ও সম্পন্ন হয়েছে'
		}
	];
</script>

<div class="rounded-2xl border border-slate-200/80 bg-white p-4 sm:p-5 space-y-4 shadow-xs">
	<div class="flex items-center justify-between">
		<h4 class="text-xs font-bold text-slate-800 flex items-center gap-2">
			<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
			<span>{i18n.isBangla ? 'টিকেটের বর্তমান অগ্রগতি (Issue Tracker)' : 'Issue Progress Tracker'}</span>
		</h4>

		<button
			type="button"
			onclick={() => (showHistory = !showHistory)}
			class="text-[11px] font-bold text-[#5B4DFF] hover:underline flex items-center gap-1 cursor-pointer"
		>
			<History class="w-3.5 h-3.5" />
			<span>{i18n.isBangla ? 'টাইমলাইন ইতিহাস' : 'View Timeline Log'}</span>
			{#if showHistory}
				<ChevronUp class="w-3 h-3" />
			{:else}
				<ChevronDown class="w-3 h-3" />
			{/if}
		</button>
	</div>

	<!-- Stepper Bar -->
	<div class="relative pt-2 pb-1">
		<!-- Connecting background track line -->
		<div class="absolute top-6 left-6 right-6 h-1 bg-slate-100 rounded-full -translate-y-1/2 z-0"></div>

		<!-- Filled active track line -->
		<div
			class="absolute top-6 left-6 h-1 bg-gradient-to-r from-[#5B4DFF] to-emerald-500 rounded-full -translate-y-1/2 transition-all duration-500 z-0"
			style="width: {currentStep === 0 ? '0%' : currentStep === 1 ? '33%' : currentStep === 2 ? '66%' : 'calc(100% - 3rem)'}"
		></div>

		<!-- Step Nodes -->
		<div class="relative z-10 flex items-center justify-between">
			{#each steps as st, i}
				{@const Icon = st.icon}
				{@const isCompleted = i < currentStep}
				{@const isCurrent = i === currentStep}
				<div class="flex flex-col items-center text-center max-w-[80px] sm:max-w-[110px]">
					<!-- Icon circle -->
					<div
						class="w-8 h-8 sm:w-9 sm:h-9 rounded-full flex items-center justify-center transition-all duration-300 {isCompleted
							? 'bg-emerald-500 text-white shadow-xs'
							: isCurrent
								? 'bg-[#5B4DFF] text-white ring-4 ring-[#5B4DFF]/20 shadow-sm scale-110'
								: 'bg-white border-2 border-slate-200 text-slate-400'}"
					>
						{#if isCompleted}
							<CheckCircle2 class="w-4 h-4 sm:w-5 sm:h-5 stroke-[2.5]" />
						{:else}
							<Icon class="w-4 h-4 sm:w-4.5 sm:h-4.5 {isCurrent ? 'animate-pulse' : ''}" />
						{/if}
					</div>

					<!-- Label -->
					<p
						class="text-[11px] sm:text-xs font-bold mt-2 {isCurrent
							? 'text-[#5B4DFF]'
							: isCompleted
								? 'text-emerald-700'
								: 'text-slate-400'}"
					>
						{i18n.isBangla ? st.titleBn : st.titleEn}
					</p>

					<!-- Short subtext on desktop -->
					<span class="hidden sm:block text-[9px] text-slate-400 mt-0.5 leading-tight">
						{i18n.isBangla ? st.descBn : st.descEn}
					</span>
				</div>
			{/each}
		</div>
	</div>

	<!-- Collapsible Timeline Log (Pathao Benchmark) -->
	{#if showHistory}
		<div class="pt-3 border-t border-slate-100 space-y-2 animate-in fade-in duration-200">
			{#if resolvedAt}
				<div class="flex items-start gap-2.5 text-xs">
					<div class="w-2 h-2 rounded-full bg-emerald-500 mt-1.5 shrink-0"></div>
					<div>
						<p class="font-bold text-slate-800">
							{i18n.isBangla ? 'টিকেট সমাধান সম্পন্ন ও ক্লোজড' : 'Ticket marked as resolved/closed'}
						</p>
						<span class="text-[10px] text-slate-400 font-mono">
							{new Date(resolvedAt).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
						</span>
					</div>
				</div>
			{/if}

			{#if updatedAt && updatedAt !== createdAt}
				<div class="flex items-start gap-2.5 text-xs">
					<div class="w-2 h-2 rounded-full bg-[#5B4DFF] mt-1.5 shrink-0"></div>
					<div>
						<p class="font-bold text-slate-800">
							{i18n.isBangla ? 'টিকেটে সর্বশেষ আপডেট ও অগ্রগতি' : 'Latest activity & status update'}
						</p>
						<span class="text-[10px] text-slate-400 font-mono">
							{new Date(updatedAt).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
						</span>
					</div>
				</div>
			{/if}

			{#if createdAt}
				<div class="flex items-start gap-2.5 text-xs">
					<div class="w-2 h-2 rounded-full bg-slate-300 mt-1.5 shrink-0"></div>
					<div>
						<p class="font-bold text-slate-800">
							{i18n.isBangla ? 'টিকেট সফলভাবে সিস্টেমে তৈরি হয়েছে' : 'Support ticket created'}
						</p>
						<span class="text-[10px] text-slate-400 font-mono">
							{new Date(createdAt).toLocaleString(i18n.isBangla ? 'bn-BD' : 'en-US')}
						</span>
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
