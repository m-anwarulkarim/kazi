<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { Sparkles, Send, Wand2, MessageSquareReply, Loader2 } from 'lucide-svelte';

	let merchantId = $state('');
	let question = $state('');
	let copilotReply = $state('');
	let copilotInsights = $state<string[]>([]);
	let copilotSuggestions = $state<string[]>([]);
	let copilotMetrics = $state<any>(null);
	let asking = $state(false);

	let menuItemName = $state('');
	let menuPrice = $state(320);
	let generatedDesc = $state('');
	let genLoading = $state(false);

	let reviewText = $state('');
	let reviewRating = $state(4);
	let suggestedReply = $state('');
	let replyLoading = $state(false);

	const QUICK_PROMPTS = [
		'গত সপ্তাহে আমার বিক্রয় বাড়াতে কোন ৩টি পদক্ষেপ নেওয়া উচিত?',
		'লাঞ্চ আওয়ারে কম্বো অফার কীভাবে সাজালে অর্ডার ভ্যালু বাড়বে?',
		'রাইডার ওয়েটিং টাইম কমানোর জন্য কিচেন প্রিপ টিপস দাও'
	];

	onMount(async () => {
		try {
			const res = await api.get<{ id: string }>('/restaurants/my');
			if (res.success && res.data?.id) merchantId = res.data.id;
		} catch {
			// optional
		}
	});

	async function askCopilot(promptText?: string) {
		const q = (promptText || question).trim();
		if (!q) return;
		question = q;
		asking = true;
		try {
			const res = await api.post<{
				advice?: string;
				reply?: string;
				answer?: string;
				content?: string;
				insights?: string[];
				suggestions?: string[];
				metrics?: any;
			}>('/ai/merchant/copilot', {
				message: q,
				question: q,
				merchant_id: merchantId,
				language: 'bn'
			});
			if (res.success && res.data) {
				copilotReply = res.data.reply || res.data.advice || res.data.answer || res.data.content || '';
				copilotInsights = Array.isArray(res.data.insights) ? res.data.insights : [];
				copilotSuggestions = Array.isArray(res.data.suggestions) ? res.data.suggestions : [];
				if (res.data.metrics) copilotMetrics = res.data.metrics;
			} else {
				toast.error(res.error || 'AI উত্তর দিতে পারেনি');
			}
		} catch {
			toast.error('AI সার্ভারে যোগাযোগ করা যায়নি');
		} finally {
			asking = false;
		}
	}

	async function generateMenuCopy() {
		if (!menuItemName.trim()) return;
		genLoading = true;
		try {
			const res = await api.post<{ description?: string; tagline?: string }>('/ai/merchant/menu-gen', {
				item_name: menuItemName.trim(),
				price: menuPrice,
				language: 'bn'
			});
			if (res.success && res.data) {
				generatedDesc = res.data.description || res.data.tagline || '';
				toast.success('মেনু বিবরণ তৈরি হয়েছে!');
			}
		} finally {
			genLoading = false;
		}
	}

	async function generateReviewReply() {
		if (!reviewText.trim()) return;
		replyLoading = true;
		try {
			const res = await api.post<{ reply?: string; suggested_reply?: string }>('/ai/merchant/review-reply', {
				review_text: reviewText.trim(),
				rating: reviewRating,
				language: 'bn'
			});
			if (res.success && res.data) {
				suggestedReply = res.data.reply || res.data.suggested_reply || '';
				toast.success('রিভিউ রিপ্লাই তৈরি হয়েছে!');
			}
		} finally {
			replyLoading = false;
		}
	}
</script>

<svelte:head>
	<title>AI বিজনেস কো-পাইলট | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2">
			<Sparkles class="w-6 h-6 text-[#5B4DFF]" />
			<span>মার্চেন্ট AI বিজনেস কো-পাইলট</span>
		</h1>
		<p class="text-xs text-slate-500 mt-1">বিক্রয় বিশ্লেষণ, মেনু ডিসক্রিপশন রাইটিং এবং কাস্টমার রিভিউ রিপ্লাই — সব এক জায়গায়</p>
	</div>

	<!-- Business Copilot Chat -->
	<Card class="rounded-3xl border-violet-200/80 shadow-xs">
		<CardHeader class="border-b border-slate-100 pb-3">
			<CardTitle class="text-sm font-bold flex items-center gap-2"><Sparkles class="w-4 h-4 text-[#5B4DFF]" /> বিজনেস স্ট্র্যাটেজি অ্যাসিস্ট্যান্ট</CardTitle>
		</CardHeader>
		<CardContent class="p-5 space-y-4">
			<div class="flex flex-wrap gap-2">
				{#each QUICK_PROMPTS as qp}
					<button type="button" onclick={() => askCopilot(qp)} class="px-3 py-1.5 rounded-full text-[11px] font-bold bg-violet-50 hover:bg-violet-100 text-[#5B4DFF] border border-violet-200 cursor-pointer">
						✨ {qp}
					</button>
				{/each}
			</div>

			<div class="flex gap-2">
				<input
					bind:value={question}
					placeholder="আপনার রেস্তোরাঁর বিক্রয়, প্রাইসিং বা প্রমোশন নিয়ে যেকোনো প্রশ্ন করুন..."
					onkeydown={(e) => e.key === 'Enter' && askCopilot()}
					class="flex-1 h-11 px-4 rounded-2xl border border-slate-200 text-sm"
				/>
				<Button onclick={() => askCopilot()} disabled={asking} class="h-11 px-5 rounded-2xl bg-[#5B4DFF] text-white font-bold text-xs cursor-pointer">
					{#if asking}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Send class="w-4 h-4 mr-1.5" /> জিজ্ঞাসা করুন{/if}
				</Button>
			</div>

			{#if copilotReply}
				<div class="p-4 rounded-2xl bg-slate-50 border border-slate-200 space-y-3">
					<div class="text-sm text-slate-800 whitespace-pre-line leading-relaxed">
						{copilotReply}
					</div>
					{#if copilotInsights.length > 0}
						<div class="pt-2 border-t border-slate-200/70 space-y-1">
							<p class="text-[11px] font-bold text-slate-500">তাৎক্ষণিক ইনসাইটস:</p>
							<div class="flex flex-wrap gap-1.5">
								{#each copilotInsights as ins}
									<span class="px-2.5 py-1 rounded-lg bg-white border border-slate-200 text-[11px] text-slate-700">{ins}</span>
								{/each}
							</div>
						</div>
					{/if}
					{#if copilotSuggestions.length > 0}
						<div class="flex flex-wrap gap-1.5 pt-1">
							{#each copilotSuggestions as sg}
								<button type="button" onclick={() => askCopilot(sg)} class="px-2.5 py-1 rounded-full bg-violet-50 hover:bg-violet-100 text-[#5B4DFF] text-[11px] font-semibold border border-violet-200 cursor-pointer">
									→ {sg}
								</button>
							{/each}
						</div>
					{/if}
				</div>
			{/if}
		</CardContent>
	</Card>

	<!-- Two Side-by-Side AI Tools -->
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
		<Card class="rounded-3xl border-slate-200/80">
			<CardHeader class="border-b border-slate-100 pb-3">
				<CardTitle class="text-sm font-bold flex items-center gap-2"><Wand2 class="w-4 h-4 text-emerald-600" /> AI মেনু ডিসক্রিপশন জেনারেটর</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3">
				<div class="grid grid-cols-3 gap-2">
					<input bind:value={menuItemName} placeholder="ডিশের নাম (যেমন: বিফ তেহারি)" class="col-span-2 h-10 px-3 rounded-xl border border-slate-200 text-xs" />
					<input type="number" bind:value={menuPrice} placeholder="মূল্য ৳" class="h-10 px-3 rounded-xl border border-slate-200 text-xs" />
				</div>
				<Button size="sm" onclick={generateMenuCopy} disabled={genLoading} class="w-full rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer">
					{genLoading ? 'তৈরি হচ্ছে...' : 'লোভনীয় বিবরণ তৈরি করুন'}
				</Button>
				{#if generatedDesc}
					<div class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-xs text-emerald-900 whitespace-pre-line">{generatedDesc}</div>
				{/if}
			</CardContent>
		</Card>

		<Card class="rounded-3xl border-slate-200/80">
			<CardHeader class="border-b border-slate-100 pb-3">
				<CardTitle class="text-sm font-bold flex items-center gap-2"><MessageSquareReply class="w-4 h-4 text-amber-600" /> AI রিভিউ রিপ্লাই ড্রাফট</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3">
				<textarea bind:value={reviewText} rows="2" placeholder="কাস্টমারের রিভিউ পেস্ট করুন..." class="w-full p-3 rounded-xl border border-slate-200 text-xs"></textarea>
				<div class="flex items-center justify-between gap-2">
					<select bind:value={reviewRating} class="h-9 px-3 rounded-xl border border-slate-200 text-xs bg-white">
						<option value={5}>⭐ ৫ স্টার</option>
						<option value={4}>⭐ ৪ স্টার</option>
						<option value={3}>⭐ ৩ স্টার</option>
						<option value={2}>⭐ ২ স্টার</option>
						<option value={1}>⭐ ১ স্টার</option>
					</select>
					<Button size="sm" onclick={generateReviewReply} disabled={replyLoading} class="rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold cursor-pointer">
						{replyLoading ? 'লিখছে...' : 'পেশাদার রিপ্লাই তৈরি করুন'}
					</Button>
				</div>
				{#if suggestedReply}
					<div class="p-3 rounded-xl bg-amber-50 border border-amber-200 text-xs text-amber-950 whitespace-pre-line">{suggestedReply}</div>
				{/if}
			</CardContent>
		</Card>
	</div>
</div>
