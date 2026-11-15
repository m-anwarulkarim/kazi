<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		ArrowLeft,
		Sparkles,
		Clock,
		Bell,
		ShieldCheck,
		Layers,
		CheckCircle2
	} from 'lucide-svelte';

	interface Props {
		title?: string;
		englishTitle?: string;
		category?: string;
		description?: string;
		icon?: any;
		backUrl?: string;
		backLabel?: string;
	}

	let {
		title = 'এই ফিচারটি শীঘ্রই আসছে',
		englishTitle = 'Coming Soon',
		category = 'মডিউল আপডেট',
		description = 'আমরা আপনার ই-কমার্স অভিজ্ঞতাকে আরও গতিশীল ও স্বয়ংক্রিয় করতে এই ফিচারটির উন্নয়ন কার্যক্রম সম্পন্ন করছি। পরবর্তী আপডেটে এই অপশনটি সম্পূর্ণ লাইভ হবে।',
		icon: CustomIcon,
		backUrl = '/admin/settings',
		backLabel = 'সেটিংস তালিকায় ফিরুন'
	}: Props = $props();

	let notified = $state(false);

	function handleNotify() {
		notified = true;
		toast.success('ধন্যবাদ! এই মডিউলটি উন্মুক্ত হওয়ার সাথে সাথে আপনাকে নোটিফিকেশন পাঠানো হবে।');
	}
</script>

<svelte:head>
	<title>{title} | Coming Soon | Admin</title>
</svelte:head>

<div class="space-y-6 max-w-3xl mx-auto py-6 sm:py-10 px-2 sm:px-4">
	<!-- Top Navigation -->
	<div>
		<a
			href={backUrl}
			class="inline-flex items-center gap-2 text-xs sm:text-sm font-bold text-slate-500 hover:text-[#5B4DFF] transition-colors group"
		>
			<span class="w-8 h-8 rounded-xl bg-white border border-slate-200/80 flex items-center justify-center text-slate-500 group-hover:border-[#5B4DFF]/40 group-hover:text-[#5B4DFF] group-hover:-translate-x-0.5 transition-all shadow-2xs">
				<ArrowLeft class="w-4 h-4" />
			</span>
			<span>{backLabel}</span>
		</a>
	</div>

	<!-- Main Coming Soon Showcase Card -->
	<div class="relative bg-white rounded-3xl p-8 sm:p-12 border border-slate-200/80 shadow-sm overflow-hidden text-center">
		<!-- Decorative Background Glows -->
		<div class="absolute -top-24 -left-24 w-72 h-72 bg-violet-400/10 rounded-full blur-3xl pointer-events-none"></div>
		<div class="absolute -bottom-24 -right-24 w-72 h-72 bg-indigo-400/10 rounded-full blur-3xl pointer-events-none"></div>

		<div class="relative z-10 max-w-xl mx-auto space-y-6">
			<!-- Pulsing Badge -->
			<div class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-violet-50 border border-violet-200/70 text-[#5B4DFF] text-xs font-bold shadow-2xs">
				<span class="relative flex h-2 w-2">
					<span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-[#5B4DFF] opacity-75"></span>
					<span class="relative inline-flex rounded-full h-2 w-2 bg-[#5B4DFF]"></span>
				</span>
				<span>{category}</span>
				<span class="text-violet-300">•</span>
				<span class="text-slate-600">Coming Soon</span>
			</div>

			<!-- Center Icon with Aura -->
			<div class="relative mx-auto w-20 h-20 sm:w-24 sm:h-24 flex items-center justify-center">
				<div class="absolute inset-0 rounded-3xl bg-[#5B4DFF]/10 animate-pulse"></div>
				<div class="w-16 h-16 sm:w-20 sm:h-20 rounded-2xl bg-gradient-to-tr from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center shadow-lg shadow-violet-500/25 relative">
					{#if CustomIcon}
						<CustomIcon class="w-8 h-8 sm:w-10 sm:h-10 text-white" />
					{:else}
						<Sparkles class="w-8 h-8 sm:w-10 sm:h-10 text-white" />
					{/if}
				</div>
			</div>

			<!-- Title & Headings -->
			<div class="space-y-2">
				<h1 class="text-2xl sm:text-3xl font-black text-slate-900 tracking-tight">
					{title}
				</h1>
				{#if englishTitle}
					<p class="text-xs sm:text-sm font-semibold text-slate-400 uppercase tracking-widest">
						{englishTitle}
					</p>
				{/if}
			</div>

			<!-- Well-written friendly message -->
			<div class="space-y-3">
				<p class="text-sm sm:text-base text-slate-600 leading-relaxed font-medium">
					{description}
				</p>
				<p class="text-xs sm:text-sm text-slate-400 leading-relaxed">
					This feature is currently under active development and will be available in our upcoming release. We appreciate your patience while we craft the best experience for you.
				</p>
			</div>

			<!-- Feature Highlights / Status Pills -->
			<div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-3 text-left">
				<div class="p-3.5 rounded-2xl bg-slate-50/80 border border-slate-200/70 flex items-center gap-2.5">
					<div class="w-8 h-8 rounded-xl bg-violet-100 text-[#5B4DFF] flex items-center justify-center shrink-0">
						<Clock class="w-4 h-4" />
					</div>
					<div>
						<div class="text-[11px] font-bold text-slate-800">অগ্রগতি</div>
						<div class="text-[10px] text-slate-500">নির্মাণাধীন (In Dev)</div>
					</div>
				</div>

				<div class="p-3.5 rounded-2xl bg-slate-50/80 border border-slate-200/70 flex items-center gap-2.5">
					<div class="w-8 h-8 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0">
						<ShieldCheck class="w-4 h-4" />
					</div>
					<div>
						<div class="text-[11px] font-bold text-slate-800">নিরাপত্তা</div>
						<div class="text-[10px] text-slate-500">এন্টারপ্রাইজ রেডি</div>
					</div>
				</div>

				<div class="p-3.5 rounded-2xl bg-slate-50/80 border border-slate-200/70 flex items-center gap-2.5">
					<div class="w-8 h-8 rounded-xl bg-indigo-100 text-indigo-700 flex items-center justify-center shrink-0">
						<Layers class="w-4 h-4" />
					</div>
					<div>
						<div class="text-[11px] font-bold text-slate-800">সংস্করণ</div>
						<div class="text-[10px] text-slate-500">ভার্সন v2.4 শিডিউল</div>
					</div>
				</div>
			</div>

			<!-- CTA Buttons -->
			<div class="pt-4 flex flex-col sm:flex-row items-center justify-center gap-3">
				<Button
					href={backUrl}
					class="w-full sm:w-auto bg-[#5B4DFF] hover:bg-[#4838F5] text-white rounded-xl text-xs sm:text-sm font-bold px-6 h-11 shadow-sm shadow-[#5B4DFF]/25 gap-2"
				>
					<ArrowLeft class="w-4 h-4" />
					<span>{backLabel}</span>
				</Button>

				<Button
					type="button"
					variant="outline"
					onclick={handleNotify}
					disabled={notified}
					class="w-full sm:w-auto rounded-xl text-xs sm:text-sm font-bold px-6 h-11 border-slate-200 text-slate-700 hover:bg-slate-50 gap-2"
				>
					{#if notified}
						<CheckCircle2 class="w-4 h-4 text-emerald-600" />
						<span class="text-emerald-600">নোটিফিকেশন সক্রিয় হয়েছে</span>
					{:else}
						<Bell class="w-4 h-4 text-slate-500" />
						<span>আপডেট হলে আমাকে জানান</span>
					{/if}
				</Button>
			</div>
		</div>
	</div>
</div>
