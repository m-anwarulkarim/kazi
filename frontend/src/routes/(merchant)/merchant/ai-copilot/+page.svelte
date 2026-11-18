<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		Send,
		Wand2,
		MessageSquareReply,
		Loader2,
		Copy,
		Check,
		Trash2,
		Store,
		TrendingUp,
		ShoppingBag,
		Star,
		Receipt,
		Flame
	} from 'lucide-svelte';
	import { t, i18n, formatNumber, formatPrice } from '$lib/i18n/index.svelte.js';

	interface MerchantProfile {
		id: string;
		business_name?: string;
		rating_avg?: number;
		rating_count?: number;
	}

	interface CopilotMetrics {
		business_name?: string;
		rating_avg?: number;
		rating_count?: number;
		orders_7_days?: number;
		revenue_7_days_bdt?: number;
		orders_today?: number;
		avg_order_value_bdt?: number;
		top_items?: string[];
	}

	interface ChatMessage {
		id: string;
		role: 'user' | 'assistant';
		text: string;
		insights?: string[];
		suggestions?: string[];
		modelUsed?: string;
	}

	interface RecentReview {
		review_id: string;
		user_name: string;
		rating: number;
		comment: string;
		created_at?: string;
	}

	interface MenuGenResult {
		description: string;
		tagline: string;
		suggested_tags: string[];
		model_used?: string;
		cached?: boolean;
	}

	interface ReviewReplyResult {
		reply: string;
		sentiment: string;
		model_used?: string;
		cached?: boolean;
	}

	interface FormattedLine {
		isBullet: boolean;
		segments: Array<{ bold: boolean; text: string }>;
	}

	let merchantProfile = $state<MerchantProfile | null>(null);
	let copilotMetrics = $state<CopilotMetrics | null>(null);
	let messages = $state<ChatMessage[]>([]);
	let question = $state('');
	let asking = $state(false);
	let copiedKey = $state<string | null>(null);

	// Menu Description Generator state
	let menuItemName = $state('');
	let menuPrice = $state(320);
	let menuFoodType = $state<'NON_VEG' | 'VEG'>('NON_VEG');
	let menuSpicyLevel = $state<'mild' | 'medium' | 'hot'>('medium');
	let menuResult = $state<MenuGenResult | null>(null);
	let genLoading = $state(false);

	// Review Reply Drafter state
	let recentReviews = $state<RecentReview[]>([]);
	let reviewText = $state('');
	let reviewRating = $state(4);
	let reviewTone = $state<'warm' | 'professional' | 'apologetic'>('warm');
	let reviewCustomerName = $state('');
	let replyResult = $state<ReviewReplyResult | null>(null);
	let replyLoading = $state(false);

	let quickPrompts = $derived.by(() =>
		i18n.isBangla
			? [
					'গত সপ্তাহে আমার বিক্রয় বাড়াতে কোন ৩টি পদক্ষেপ নেওয়া উচিত?',
					'লাঞ্চ আওয়ারে কম্বো অফার কীভাবে সাজালে অর্ডার ভ্যালু বাড়বে?',
					'রাইডার ওয়েটিং টাইম কমানোর জন্য কিচেন প্রিপ টিপস দাও'
				]
			: [
					'What 3 actions should I take to boost my 7-day sales?',
					'How can I bundle lunch combos to increase average order value?',
					'Give kitchen prep tips to reduce rider waiting time during peak hours'
				]
	);

	let displayStoreName = $derived(
		copilotMetrics?.business_name || merchantProfile?.business_name || ''
	);
	let displayRating = $derived(
		copilotMetrics?.rating_avg ?? merchantProfile?.rating_avg ?? null
	);
	let displayRatingCount = $derived(
		copilotMetrics?.rating_count ?? merchantProfile?.rating_count ?? null
	);

	function parseMarkdownLines(raw: string): FormattedLine[] {
		const lines = (raw || '').replace(/\r\n/g, '\n').split('\n');
		return lines.map((rawLine) => {
			const trimmed = rawLine.trim();
			const bulletMatch = trimmed.match(/^(?:[-*•])\s+(.*)$/);
			const isBullet = Boolean(bulletMatch);
			const content = bulletMatch ? bulletMatch[1] : rawLine.replace(/^#{1,6}\s+/, '');

			const segments: Array<{ bold: boolean; text: string }> = [];
			const regex = /\*\*([^*]+)\*\*/g;
			let lastIndex = 0;
			let match: RegExpExecArray | null;
			while ((match = regex.exec(content)) !== null) {
				if (match.index > lastIndex) {
					segments.push({ bold: false, text: content.slice(lastIndex, match.index) });
				}
				segments.push({ bold: true, text: match[1] });
				lastIndex = regex.lastIndex;
			}
			if (lastIndex < content.length) {
				segments.push({ bold: false, text: content.slice(lastIndex) });
			}
			if (segments.length === 0) {
				segments.push({ bold: false, text: '' });
			}
			return { isBullet, segments };
		});
	}

	function extractErrMsg(err: unknown, fallback: string): string {
		if (err instanceof Error && err.message) return err.message;
		return fallback;
	}

	async function copyText(text: string, key: string) {
		try {
			await navigator.clipboard.writeText(text);
			copiedKey = key;
			toast.success(t('mcop_copied'));
			setTimeout(() => {
				if (copiedKey === key) copiedKey = null;
			}, 1800);
		} catch {
			toast.error(i18n.isBangla ? 'কপি করা যায়নি' : 'Could not copy to clipboard');
		}
	}

	function sentimentBadgeClass(sentiment: string): string {
		switch (sentiment?.toLowerCase()) {
			case 'positive':
				return 'bg-emerald-100 text-emerald-700 border-emerald-200';
			case 'negative':
				return 'bg-rose-100 text-rose-700 border-rose-200';
			default:
				return 'bg-amber-100 text-amber-700 border-amber-200';
		}
	}

	function sentimentLabel(sentiment: string): string {
		switch (sentiment?.toLowerCase()) {
			case 'positive':
				return i18n.isBangla ? 'ইতিবাচক (Positive)' : 'Positive';
			case 'negative':
				return i18n.isBangla ? 'নেতিবাচক (Negative)' : 'Negative';
			default:
				return i18n.isBangla ? 'নিরপেক্ষ (Neutral)' : 'Neutral';
		}
	}

	onMount(async () => {
		const [myResult, revResult] = await Promise.allSettled([
			api.get<MerchantProfile>('/restaurants/my'),
			api.get<RecentReview[]>('/restaurants/my/reviews?limit=6')
		]);
		if (myResult.status === 'fulfilled' && myResult.value.success && myResult.value.data) {
			merchantProfile = myResult.value.data;
		}
		if (
			revResult.status === 'fulfilled' &&
			revResult.value.success &&
			Array.isArray(revResult.value.data)
		) {
			recentReviews = revResult.value.data.filter((r) => Boolean(r.comment?.trim()));
		}
	});

	async function askCopilot(promptText?: string) {
		const q = (promptText ?? question).trim();
		if (!q || asking) return;
		question = '';
		const userMsgId = `u-${Date.now()}`;
		messages = [...messages, { id: userMsgId, role: 'user', text: q }];
		asking = true;

		try {
			const res = await api.post<{
				advice?: string;
				reply?: string;
				answer?: string;
				content?: string;
				insights?: string[];
				suggestions?: string[];
				metrics?: CopilotMetrics;
				model_used?: string;
			}>('/ai/merchant/copilot', {
				message: q,
				question: q,
				merchant_id: merchantProfile?.id || '',
				language: i18n.locale
			});

			if (res.success && res.data) {
				const replyText =
					res.data.reply || res.data.advice || res.data.answer || res.data.content || '';
				if (res.data.metrics) copilotMetrics = res.data.metrics;
				messages = [
					...messages,
					{
						id: `a-${Date.now()}`,
						role: 'assistant',
						text: replyText,
						insights: Array.isArray(res.data.insights) ? res.data.insights : [],
						suggestions: Array.isArray(res.data.suggestions) ? res.data.suggestions : [],
						modelUsed: res.data.model_used
					}
				];
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'AI উত্তর দিতে পারেনি' : 'AI could not generate a response')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla
						? 'AI সার্ভারে যোগাযোগ করা যায়নি'
						: 'Could not reach AI Copilot service'
				)
			);
		} finally {
			asking = false;
		}
	}

	function clearChat() {
		messages = [];
	}

	async function generateMenuCopy(e: SubmitEvent) {
		e.preventDefault();
		if (!menuItemName.trim()) {
			toast.error(i18n.isBangla ? 'ডিশের নাম লিখুন' : 'Please enter a dish name');
			return;
		}
		genLoading = true;
		try {
			const res = await api.post<MenuGenResult>('/ai/merchant/menu-gen', {
				item_name: menuItemName.trim(),
				price: Number(menuPrice) || 0,
				food_type: menuFoodType,
				spicy_level: menuSpicyLevel,
				category: 'Main Course',
				language: i18n.locale
			});
			if (res.success && res.data) {
				menuResult = {
					description: res.data.description || '',
					tagline: res.data.tagline || '',
					suggested_tags: Array.isArray(res.data.suggested_tags)
						? res.data.suggested_tags
						: [],
					model_used: res.data.model_used,
					cached: res.data.cached
				};
				toast.success(
					i18n.isBangla ? 'মেনু বিবরণ তৈরি হয়েছে!' : 'Appetizing menu copy generated!'
				);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'মেনু বিবরণ তৈরি করা যায়নি' : 'Failed to generate menu copy')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'মেনু বিবরণ তৈরি ব্যর্থ হয়েছে' : 'Failed to generate menu copy'
				)
			);
		} finally {
			genLoading = false;
		}
	}

	function loadReviewPreset(rev: RecentReview) {
		reviewText = rev.comment;
		reviewRating = Math.min(5, Math.max(1, Math.round(rev.rating || 4)));
		reviewCustomerName = rev.user_name || '';
		if (reviewRating <= 2) {
			reviewTone = 'apologetic';
		} else if (reviewRating === 3) {
			reviewTone = 'professional';
		} else {
			reviewTone = 'warm';
		}
	}

	async function generateReviewReply(e: SubmitEvent) {
		e.preventDefault();
		if (!reviewText.trim()) {
			toast.error(
				i18n.isBangla ? 'কাস্টমারের রিভিউ লিখুন' : 'Please enter or select a customer review'
			);
			return;
		}
		replyLoading = true;
		try {
			const res = await api.post<ReviewReplyResult & { suggested_reply?: string }>(
				'/ai/merchant/review-reply',
				{
					review_text: reviewText.trim(),
					rating: Number(reviewRating) || 4,
					tone: reviewTone,
					customer_name: reviewCustomerName.trim() || undefined,
					restaurant_name: displayStoreName || undefined,
					language: i18n.locale
				}
			);
			if (res.success && res.data) {
				replyResult = {
					reply: res.data.reply || res.data.suggested_reply || '',
					sentiment: res.data.sentiment || (reviewRating >= 4 ? 'positive' : reviewRating <= 2 ? 'negative' : 'neutral'),
					model_used: res.data.model_used,
					cached: res.data.cached
				};
				toast.success(
					i18n.isBangla ? 'রিভিউ রিপ্লাই তৈরি হয়েছে!' : 'Smart review reply drafted!'
				);
			} else {
				toast.error(
					res.error ||
						res.message ||
						(i18n.isBangla ? 'রিপ্লাই তৈরি করা যায়নি' : 'Failed to draft review reply')
				);
			}
		} catch (err) {
			toast.error(
				extractErrMsg(
					err,
					i18n.isBangla ? 'রিপ্লাই তৈরি ব্যর্থ হয়েছে' : 'Failed to draft review reply'
				)
			);
		} finally {
			replyLoading = false;
		}
	}
</script>

<svelte:head>
	<title>{t('mcop_page_title')} | KAZI Merchant</title>
</svelte:head>

<div class="space-y-6 max-w-6xl mx-auto">
	<!-- Page Header -->
	<div>
		<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
			<span class="w-9 h-9 rounded-2xl bg-[#5B4DFF]/10 flex items-center justify-center">
				<Sparkles class="w-5 h-5 text-[#5B4DFF]" />
			</span>
			<span>{t('mcop_heading')}</span>
		</h1>
		<p class="text-xs text-slate-500 mt-1">{t('mcop_subtitle')}</p>
	</div>

	<!-- Live Store Snapshot Bar -->
	{#if displayStoreName || copilotMetrics || displayRating !== null}
		<Card class="rounded-3xl border-violet-200/70 bg-gradient-to-r from-violet-50/70 via-white to-indigo-50/50 shadow-xs">
			<CardContent class="p-4 sm:p-5 space-y-3">
				<div class="flex items-center justify-between flex-wrap gap-2">
					<div class="flex items-center gap-2">
						<Store class="w-4 h-4 text-[#5B4DFF]" />
						<span class="text-xs font-extrabold text-slate-700 uppercase tracking-wide">
							{t('mcop_live_snapshot')}
						</span>
						{#if displayStoreName}
							<Badge class="bg-[#5B4DFF]/10 text-[#5B4DFF] border border-[#5B4DFF]/20 text-[11px] font-bold">
								{displayStoreName}
							</Badge>
						{/if}
					</div>
					{#if copilotMetrics?.orders_today != null}
						<span class="text-[11px] font-semibold text-slate-500">
							{i18n.isBangla ? 'আজকের অর্ডার' : "Today's Orders"}:
							<strong class="text-slate-800">{formatNumber(copilotMetrics.orders_today)}</strong>
						</span>
					{/if}
				</div>

				<div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
					<div class="p-3 rounded-2xl bg-white border border-slate-200/80 flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-violet-50 flex items-center justify-center shrink-0">
							<ShoppingBag class="w-4 h-4 text-[#5B4DFF]" />
						</div>
						<div>
							<p class="text-[11px] text-slate-500 font-medium">{t('mcop_metric_orders_7d')}</p>
							<p class="text-base font-black text-slate-900">
								{copilotMetrics?.orders_7_days != null
									? formatNumber(copilotMetrics.orders_7_days)
									: '—'}
							</p>
						</div>
					</div>

					<div class="p-3 rounded-2xl bg-white border border-slate-200/80 flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-emerald-50 flex items-center justify-center shrink-0">
							<TrendingUp class="w-4 h-4 text-emerald-600" />
						</div>
						<div>
							<p class="text-[11px] text-slate-500 font-medium">{t('mcop_metric_rev_7d')}</p>
							<p class="text-base font-black text-slate-900">
								{copilotMetrics?.revenue_7_days_bdt != null
									? formatPrice(Math.round(copilotMetrics.revenue_7_days_bdt))
									: '—'}
							</p>
						</div>
					</div>

					<div class="p-3 rounded-2xl bg-white border border-slate-200/80 flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-sky-50 flex items-center justify-center shrink-0">
							<Receipt class="w-4 h-4 text-sky-600" />
						</div>
						<div>
							<p class="text-[11px] text-slate-500 font-medium">{t('mcop_metric_aov')}</p>
							<p class="text-base font-black text-slate-900">
								{copilotMetrics?.avg_order_value_bdt != null
									? formatPrice(Math.round(copilotMetrics.avg_order_value_bdt))
									: '—'}
							</p>
						</div>
					</div>

					<div class="p-3 rounded-2xl bg-white border border-slate-200/80 flex items-center gap-3">
						<div class="w-9 h-9 rounded-xl bg-amber-50 flex items-center justify-center shrink-0">
							<Star class="w-4 h-4 text-amber-500" />
						</div>
						<div>
							<p class="text-[11px] text-slate-500 font-medium">{t('mcop_metric_rating')}</p>
							<p class="text-base font-black text-slate-900">
								{#if displayRating !== null}
									{formatNumber(Number(displayRating).toFixed(1))}
									{#if displayRatingCount !== null}
										<span class="text-[11px] font-semibold text-slate-400">
											({formatNumber(displayRatingCount)})
										</span>
									{/if}
								{:else}
									—
								{/if}
							</p>
						</div>
					</div>
				</div>

				{#if copilotMetrics?.top_items && copilotMetrics.top_items.length > 0}
					<div class="flex items-center flex-wrap gap-1.5 pt-1">
						<span class="text-[11px] font-bold text-slate-500 inline-flex items-center gap-1 mr-1">
							<Flame class="w-3.5 h-3.5 text-orange-500" />
							{i18n.isBangla ? 'টপ আইটেম:' : 'Top Items:'}
						</span>
						{#each copilotMetrics.top_items as item}
							<span class="px-2.5 py-0.5 rounded-full bg-white border border-slate-200 text-[11px] font-semibold text-slate-700">
								{item}
							</span>
						{/each}
					</div>
				{/if}
			</CardContent>
		</Card>
	{/if}

	<!-- Multi-Turn Business Strategy Assistant -->
	<Card class="rounded-3xl border-violet-200/80 shadow-xs">
		<CardHeader class="border-b border-slate-100 pb-3 flex flex-row items-center justify-between gap-2">
			<CardTitle class="text-sm font-black flex items-center gap-2 text-slate-900">
				<Sparkles class="w-4 h-4 text-[#5B4DFF]" />
				{t('mcop_chat_title')}
			</CardTitle>
			{#if messages.length > 0}
				<Button
					variant="outline"
					size="sm"
					onclick={clearChat}
					class="rounded-xl text-[11px] font-bold text-slate-600 hover:text-rose-600 cursor-pointer gap-1 h-8"
				>
					<Trash2 class="w-3.5 h-3.5" />
					{t('mcop_clear_chat')}
				</Button>
			{/if}
		</CardHeader>

		<CardContent class="p-5 space-y-4">
			<!-- Quick Bilingual Prompt Chips -->
			<div class="flex flex-wrap gap-2">
				{#each quickPrompts as qp}
					<button
						type="button"
						disabled={asking}
						onclick={() => askCopilot(qp)}
						class="px-3 py-1.5 rounded-full text-[11px] font-bold bg-violet-50 hover:bg-violet-100 text-[#5B4DFF] border border-violet-200 transition-colors cursor-pointer disabled:opacity-50"
					>
						✨ {qp}
					</button>
				{/each}
			</div>

			<!-- Conversation History -->
			{#if messages.length > 0}
				<div class="space-y-3 max-h-[460px] overflow-y-auto pr-1">
					{#each messages as msg (msg.id)}
						{#if msg.role === 'user'}
							<div class="flex justify-end">
								<div class="max-w-[82%] px-4 py-2.5 rounded-2xl rounded-br-md bg-[#5B4DFF] text-white text-sm font-medium shadow-xs">
									{msg.text}
								</div>
							</div>
						{:else}
							<div class="flex justify-start">
								<div class="w-full max-w-[92%] p-4 rounded-2xl rounded-bl-md bg-slate-50 border border-slate-200/90 space-y-3">
									<div class="flex items-center justify-between gap-2">
										<div class="flex items-center gap-1.5">
											<Sparkles class="w-3.5 h-3.5 text-[#5B4DFF]" />
											<span class="text-[11px] font-extrabold text-[#5B4DFF]">
												KAZI AI Copilot
											</span>
											{#if msg.modelUsed}
												<Badge variant="outline" class="text-[10px] py-0 bg-white">
													{msg.modelUsed}
												</Badge>
											{/if}
										</div>
										<button
											type="button"
											onclick={() => copyText(msg.text, msg.id)}
											class="inline-flex items-center gap-1 px-2 py-1 rounded-lg text-[11px] font-semibold text-slate-500 hover:text-[#5B4DFF] hover:bg-white border border-transparent hover:border-slate-200 cursor-pointer"
										>
											{#if copiedKey === msg.id}
												<Check class="w-3.5 h-3.5 text-emerald-600" />
												<span class="text-emerald-600">{t('mcop_copied')}</span>
											{:else}
												<Copy class="w-3.5 h-3.5" />
												<span>{t('mcop_copy_btn')}</span>
											{/if}
										</button>
									</div>

									<!-- Safe structured markdown lines (no raw ** asterisks, zero XSS risk) -->
									<div class="text-sm text-slate-800 leading-relaxed space-y-1.5">
										{#each parseMarkdownLines(msg.text) as line}
											{#if line.isBullet}
												<div class="flex items-start gap-2 pl-1">
													<span class="text-[#5B4DFF] font-black mt-0.5">•</span>
													<p class="flex-1">
														{#each line.segments as seg}
															{#if seg.bold}
																<strong class="font-bold text-slate-900">{seg.text}</strong>
															{:else}
																{seg.text}
															{/if}
														{/each}
													</p>
												</div>
											{:else if line.segments.some((s) => s.text.trim() !== '')}
												<p>
													{#each line.segments as seg}
														{#if seg.bold}
															<strong class="font-bold text-slate-900">{seg.text}</strong>
														{:else}
															{seg.text}
														{/if}
													{/each}
												</p>
											{/if}
										{/each}
									</div>

									{#if msg.insights && msg.insights.length > 0}
										<div class="pt-2.5 border-t border-slate-200/70 space-y-1.5">
											<p class="text-[11px] font-bold text-slate-500">
												{t('mcop_insights_label')}:
											</p>
											<div class="flex flex-wrap gap-1.5">
												{#each msg.insights as ins}
													<span class="px-2.5 py-1 rounded-lg bg-white border border-slate-200 text-[11px] text-slate-700 font-medium">
														{ins}
													</span>
												{/each}
											</div>
										</div>
									{/if}

									{#if msg.suggestions && msg.suggestions.length > 0}
										<div class="flex flex-wrap gap-1.5 pt-1">
											{#each msg.suggestions as sg}
												<button
													type="button"
													disabled={asking}
													onclick={() => askCopilot(sg)}
													class="px-2.5 py-1 rounded-full bg-violet-50 hover:bg-violet-100 text-[#5B4DFF] text-[11px] font-semibold border border-violet-200 cursor-pointer disabled:opacity-50"
												>
													→ {sg}
												</button>
											{/each}
										</div>
									{/if}
								</div>
							</div>
						{/if}
					{/each}

					{#if asking}
						<div class="flex justify-start">
							<div class="px-4 py-3 rounded-2xl bg-slate-50 border border-slate-200 flex items-center gap-2 text-xs text-slate-500">
								<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
								<span>{t('loading')}</span>
							</div>
						</div>
					{/if}
				</div>
			{/if}

			<!-- Chat Input Form -->
			<form
				onsubmit={(e) => {
					e.preventDefault();
					askCopilot();
				}}
				class="flex gap-2"
			>
				<label for="copilot-question" class="sr-only">{t('mcop_chat_title')}</label>
				<input
					id="copilot-question"
					bind:value={question}
					placeholder={t('mcop_chat_ph')}
					class="flex-1 h-11 px-4 rounded-2xl border border-slate-200 bg-white text-sm outline-none focus:border-[#5B4DFF] focus:ring-2 focus:ring-[#5B4DFF]/15"
				/>
				<Button
					type="submit"
					disabled={asking || !question.trim()}
					class="h-11 px-5 rounded-2xl bg-[#5B4DFF] hover:bg-[#4A3CE8] text-white font-bold text-xs cursor-pointer gap-1.5"
				>
					{#if asking}
						<Loader2 class="w-4 h-4 animate-spin" />
					{:else}
						<Send class="w-4 h-4" />
						{t('mcop_ask_btn')}
					{/if}
				</Button>
			</form>
		</CardContent>
	</Card>

	<!-- Two Side-by-Side AI Tools -->
	<div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
		<!-- 1. AI Menu Description Generator -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs">
			<CardHeader class="border-b border-slate-100 pb-3">
				<CardTitle class="text-sm font-black flex items-center gap-2 text-slate-900">
					<Wand2 class="w-4 h-4 text-emerald-600" />
					{t('mcop_menu_title')}
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5">
				<form onsubmit={generateMenuCopy} class="space-y-3.5">
					<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
						<div class="sm:col-span-2">
							<label for="menu-dish-name" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_menu_dish_ph')}
							</label>
							<input
								id="menu-dish-name"
								type="text"
								required
								bind:value={menuItemName}
								placeholder={t('mcop_menu_dish_ph')}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-emerald-500"
							/>
						</div>
						<div>
							<label for="menu-dish-price" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_menu_price_ph')}
							</label>
							<input
								id="menu-dish-price"
								type="number"
								min="1"
								bind:value={menuPrice}
								placeholder={t('mcop_menu_price_ph')}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-emerald-500"
							/>
						</div>
					</div>

					<div class="grid grid-cols-2 gap-2.5">
						<div>
							<label for="menu-food-type" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_menu_food_type')}
							</label>
							<select
								id="menu-food-type"
								bind:value={menuFoodType}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-emerald-500"
							>
								<option value="NON_VEG">
									{i18n.isBangla ? 'নন-ভেজ (Non-Veg)' : 'Non-Veg'}
								</option>
								<option value="VEG">
									{i18n.isBangla ? 'ভেজ (Veg)' : 'Veg'}
								</option>
							</select>
						</div>

						<div>
							<label for="menu-spicy-level" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_menu_spicy')}
							</label>
							<select
								id="menu-spicy-level"
								bind:value={menuSpicyLevel}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-emerald-500"
							>
								<option value="mild">{i18n.isBangla ? 'কম ঝাল (Mild)' : 'Mild'}</option>
								<option value="medium">{i18n.isBangla ? 'মাঝারি ঝাল (Medium)' : 'Medium'}</option>
								<option value="hot">{i18n.isBangla ? 'বেশি ঝাল (Hot)' : 'Hot & Spicy'}</option>
							</select>
						</div>
					</div>

					<Button
						type="submit"
						size="sm"
						disabled={genLoading || !menuItemName.trim()}
						class="w-full h-10 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer gap-1.5"
					>
						{#if genLoading}
							<Loader2 class="w-4 h-4 animate-spin" />
							{t('mcop_menu_generating')}
						{:else}
							<Wand2 class="w-3.5 h-3.5" />
							{t('mcop_menu_btn')}
						{/if}
					</Button>
				</form>

				{#if menuResult}
					<div class="mt-4 p-4 rounded-2xl bg-emerald-50/70 border border-emerald-200 space-y-2.5">
						<div class="flex items-start justify-between gap-2">
							{#if menuResult.tagline}
								<p class="text-xs font-black text-emerald-900">“{menuResult.tagline}”</p>
							{:else}
								<span></span>
							{/if}
							<button
								type="button"
								onclick={() =>
									copyText(
										[menuResult?.tagline, menuResult?.description]
											.filter(Boolean)
											.join('\n\n'),
										'menu-copy'
									)}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white border border-emerald-200 text-[11px] font-bold text-emerald-700 hover:bg-emerald-100 cursor-pointer shrink-0"
							>
								{#if copiedKey === 'menu-copy'}
									<Check class="w-3.5 h-3.5" />
									{t('mcop_copied')}
								{:else}
									<Copy class="w-3.5 h-3.5" />
									{t('mcop_copy_btn')}
								{/if}
							</button>
						</div>

						<p class="text-xs text-emerald-950 whitespace-pre-line leading-relaxed">
							{menuResult.description}
						</p>

						{#if menuResult.suggested_tags.length > 0}
							<div class="flex flex-wrap gap-1.5 pt-1">
								{#each menuResult.suggested_tags as tag}
									<span class="px-2 py-0.5 rounded-full bg-white border border-emerald-200 text-[10px] font-bold text-emerald-800">
										#{tag}
									</span>
								{/each}
							</div>
						{/if}
					</div>
				{/if}
			</CardContent>
		</Card>

		<!-- 2. AI Review Reply Drafter -->
		<Card class="rounded-3xl border-slate-200/80 shadow-xs">
			<CardHeader class="border-b border-slate-100 pb-3">
				<CardTitle class="text-sm font-black flex items-center gap-2 text-slate-900">
					<MessageSquareReply class="w-4 h-4 text-amber-600" />
					{t('mcop_review_title')}
				</CardTitle>
			</CardHeader>
			<CardContent class="p-5 space-y-3.5">
				{#if recentReviews.length > 0}
					<div class="space-y-1.5">
						<p class="text-[11px] font-bold text-slate-500">{t('mcop_recent_reviews')}:</p>
						<div class="flex flex-wrap gap-1.5">
							{#each recentReviews.slice(0, 4) as rev (rev.review_id)}
								<button
									type="button"
									onclick={() => loadReviewPreset(rev)}
									class="px-2.5 py-1 rounded-full bg-amber-50 hover:bg-amber-100 border border-amber-200 text-[11px] font-semibold text-amber-900 max-w-[230px] truncate cursor-pointer"
									title={rev.comment}
								>
									⭐ {formatNumber(Math.round(rev.rating))} · {rev.comment}
								</button>
							{/each}
						</div>
					</div>
				{/if}

				<form onsubmit={generateReviewReply} class="space-y-3">
					<div>
						<label for="review-input" class="text-xs font-bold text-slate-700 block mb-1">
							{t('mcop_review_title')}
						</label>
						<textarea
							id="review-input"
							bind:value={reviewText}
							rows="3"
							required
							placeholder={t('mcop_review_ph')}
							class="w-full p-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-amber-500"
						></textarea>
					</div>

					<div class="grid grid-cols-2 gap-2.5">
						<div>
							<label for="review-rating" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_metric_rating')}
							</label>
							<select
								id="review-rating"
								bind:value={reviewRating}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-amber-500"
							>
								<option value={5}>⭐ {formatNumber(5)} {i18n.isBangla ? 'স্টার' : 'Stars'}</option>
								<option value={4}>⭐ {formatNumber(4)} {i18n.isBangla ? 'স্টার' : 'Stars'}</option>
								<option value={3}>⭐ {formatNumber(3)} {i18n.isBangla ? 'স্টার' : 'Stars'}</option>
								<option value={2}>⭐ {formatNumber(2)} {i18n.isBangla ? 'স্টার' : 'Stars'}</option>
								<option value={1}>⭐ {formatNumber(1)} {i18n.isBangla ? 'স্টার' : 'Star'}</option>
							</select>
						</div>

						<div>
							<label for="review-tone" class="text-xs font-bold text-slate-700 block mb-1">
								{t('mcop_review_tone')}
							</label>
							<select
								id="review-tone"
								bind:value={reviewTone}
								class="w-full h-10 px-3 rounded-xl border border-slate-200 bg-white text-xs outline-none focus:border-amber-500"
							>
								<option value="warm">{t('mcop_tone_warm')}</option>
								<option value="professional">{t('mcop_tone_professional')}</option>
								<option value="apologetic">{t('mcop_tone_apologetic')}</option>
							</select>
						</div>
					</div>

					<Button
						type="submit"
						size="sm"
						disabled={replyLoading || !reviewText.trim()}
						class="w-full h-10 rounded-xl bg-amber-600 hover:bg-amber-700 text-white text-xs font-bold cursor-pointer gap-1.5"
					>
						{#if replyLoading}
							<Loader2 class="w-4 h-4 animate-spin" />
							{t('mcop_review_writing')}
						{:else}
							<MessageSquareReply class="w-3.5 h-3.5" />
							{t('mcop_review_btn')}
						{/if}
					</Button>
				</form>

				{#if replyResult}
					<div class="p-4 rounded-2xl bg-amber-50/70 border border-amber-200 space-y-2.5">
						<div class="flex items-center justify-between gap-2">
							<Badge class="border text-[10px] font-bold {sentimentBadgeClass(replyResult.sentiment)}">
								{sentimentLabel(replyResult.sentiment)}
							</Badge>
							<button
								type="button"
								onclick={() => copyText(replyResult?.reply || '', 'review-reply')}
								class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-white border border-amber-200 text-[11px] font-bold text-amber-800 hover:bg-amber-100 cursor-pointer"
							>
								{#if copiedKey === 'review-reply'}
									<Check class="w-3.5 h-3.5 text-emerald-600" />
									<span class="text-emerald-600">{t('mcop_copied')}</span>
								{:else}
									<Copy class="w-3.5 h-3.5" />
									{t('mcop_copy_btn')}
								{/if}
							</button>
						</div>
						<p class="text-xs text-amber-950 whitespace-pre-line leading-relaxed">
							{replyResult.reply}
						</p>
					</div>
				{/if}
			</CardContent>
		</Card>
	</div>
</div>
