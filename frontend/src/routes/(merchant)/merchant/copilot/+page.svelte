<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { api } from '$lib/api';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { country } from '$lib/stores/country.svelte';
	import { merchantStore } from '../_lib/merchant.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		Send,
		TrendingUp,
		ShoppingBag,
		Star,
		Lightbulb,
		Bot,
		User,
		Loader2,
		BarChart3
	} from 'lucide-svelte';

	interface MerchantMetrics {
		business_name: string;
		rating_avg: number;
		rating_count: number;
		orders_7_days: number;
		revenue_7_days_bdt: number;
		orders_today: number;
		avg_order_value_bdt: number;
		top_items: string[];
	}

	interface CopilotMsg {
		id: string;
		role: 'user' | 'assistant';
		content: string;
		insights?: string[];
		suggestions?: string[];
		timestamp: string;
	}

	const vc = $derived(merchantStore.verticalConfig);

	const QUICK_PROMPTS = $derived([
		'How were my sales over the last 7 days?',
		'What offers should I run to boost sales?',
		vc.catalogLabels.aiPopularItemsPrompt,
		vc.catalogLabels.aiOptimizePrompt,
		'How can I raise my customer rating to 4.8+?'
	]);

	let merchantId = $state<string>('');
	let metrics = $state<MerchantMetrics | null>(null);
	let messages = $state<CopilotMsg[]>([
		{
			id: 'welcome',
			role: 'assistant',
			content: merchantStore.verticalConfig.catalogLabels.aiWelcomeMessage,
			suggestions: [
				'How were my sales over the last 7 days?',
				'What offers should I run to boost sales?',
				merchantStore.verticalConfig.catalogLabels.aiPopularItemsPrompt,
				merchantStore.verticalConfig.catalogLabels.aiOptimizePrompt
			],
			timestamp: new Date().toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' })
		}
	]);
	let inputMsg = $state('');
	let sending = $state(false);
	let chatContainer = $state<HTMLDivElement | null>(null);

	async function scrollToBottom() {
		await tick();
		if (chatContainer) {
			chatContainer.scrollTop = chatContainer.scrollHeight;
		}
	}

	async function loadMerchantContext() {
		try {
			const res = await api.get<{ id: string; business_name?: string; rating_avg?: number; rating_count?: number }>('/restaurants/my');
			if (res.success && res.data) {
				merchantId = res.data.id;
			}
		} catch {
			// handled silently; backend resolves by JWT user_id too
		}
	}

	async function sendPrompt(text?: string) {
		const query = (text ?? inputMsg).trim();
		if (!query || sending) return;

		inputMsg = '';
		const nowTime = new Date().toLocaleTimeString(i18n.isBangla ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' });
		messages = [
			...messages,
			{ id: `u-${Date.now()}`, role: 'user', content: query, timestamp: nowTime }
		];
		await scrollToBottom();

		sending = true;
		try {
			const res = await api.post<{
				reply: string;
				insights?: string[];
				suggestions?: string[];
				metrics?: MerchantMetrics;
				model_used?: string;
			}>('/ai/merchant/copilot', {
				message: query,
				merchant_id: merchantId,
				language: i18n.locale
			});

			if (res.success && res.data) {
				if (res.data.metrics) {
					metrics = res.data.metrics;
				}
				messages = [
					...messages,
					{
						id: `a-${Date.now()}`,
						role: 'assistant',
						content: res.data.reply,
						insights: res.data.insights,
						suggestions: res.data.suggestions,
						timestamp: new Date().toLocaleTimeString(i18n.isBangla ? 'bn-BD' : 'en-US', { hour: '2-digit', minute: '2-digit' })
					}
				];
			} else {
				toast.error(res.error || 'AI Copilot could not respond');
			}
		} catch {
			toast.error(t('p4_toast_06debc04'));
		} finally {
			sending = false;
			await scrollToBottom();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			sendPrompt();
		}
	}

	onMount(async () => {
		await loadMerchantContext();
	});
</script>

<div class="space-y-5 max-w-5xl">
	<!-- Header -->
	<div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 pb-4 border-b border-border/80">
		<div>
			<div class="flex items-center gap-2">
				<div class="w-9 h-9 rounded-xl bg-gradient-to-br from-primary to-violet-600 text-white flex items-center justify-center shadow-sm">
					<Sparkles class="w-5 h-5" />
				</div>
				<div>
					<h1 class="text-xl font-black text-foreground tracking-tight flex items-center gap-2">
						<span>Merchant AI Copilot</span>
						<Badge class="bg-violet-100 text-primary border border-violet-200 text-[10px] font-bold">Gemini 2.0</Badge>
					</h1>
					<p class="text-xs text-muted-foreground">Smart business insights from your live sales data to help grow revenue</p>
				</div>
			</div>
		</div>
	</div>

	<!-- Live Business Snapshot Banner (updates from Copilot DB context) -->
	{#if metrics}
		<div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
			<div class="p-4 rounded-2xl bg-background border border-border/80 shadow-xs">
				<div class="flex items-center justify-between text-[11px] font-bold text-muted-foreground">
					<span>Today's Orders</span>
					<ShoppingBag class="w-3.5 h-3.5 text-primary" />
				</div>
				<div class="text-xl font-black text-foreground font-mono mt-1">{metrics.orders_today}</div>
			</div>
			<div class="p-4 rounded-2xl bg-background border border-border/80 shadow-xs">
				<div class="flex items-center justify-between text-[11px] font-bold text-muted-foreground">
					<span>7-Day Sales</span>
					<TrendingUp class="w-3.5 h-3.5 text-emerald-600" />
				</div>
				<div class="text-xl font-black text-emerald-600 font-mono mt-1">{country.currencySymbol}{Math.round(metrics.revenue_7_days_bdt)}</div>
			</div>
			<div class="p-4 rounded-2xl bg-background border border-border/80 shadow-xs">
				<div class="flex items-center justify-between text-[11px] font-bold text-muted-foreground">
					<span>Avg Order Value</span>
					<BarChart3 class="w-3.5 h-3.5 text-amber-600" />
				</div>
				<div class="text-xl font-black text-foreground font-mono mt-1">{country.currencySymbol}{Math.round(metrics.avg_order_value_bdt)}</div>
			</div>
			<div class="p-4 rounded-2xl bg-background border border-border/80 shadow-xs">
				<div class="flex items-center justify-between text-[11px] font-bold text-muted-foreground">
					<span>Store Rating</span>
					<Star class="w-3.5 h-3.5 text-amber-500 fill-amber-400" />
				</div>
				<div class="text-xl font-black text-amber-600 font-mono mt-1 inline-flex items-center gap-1">
					<span>{metrics.rating_avg.toFixed(1)}</span>
					<Star class="w-4 h-4 fill-amber-400 text-amber-500 shrink-0" />
				</div>
			</div>
		</div>
	{/if}

	<!-- Quick Prompt Chips -->
	<div class="flex flex-wrap gap-2">
		{#each QUICK_PROMPTS as chip}
			<button
				type="button"
				onclick={() => sendPrompt(chip)}
				disabled={sending}
				class="inline-flex items-center gap-1.5 text-xs font-semibold px-3 py-1.5 rounded-full bg-background border border-border hover:border-primary hover:text-primary hover:bg-violet-50/50 text-foreground transition-all shadow-2xs cursor-pointer disabled:opacity-50"
			>
				<Sparkles class="w-3.5 h-3.5 text-primary shrink-0" />
				<span>{chip}</span>
			</button>
		{/each}
	</div>

	<!-- Chat Workspace -->
	<div class="rounded-3xl bg-background border border-border/80 shadow-sm overflow-hidden flex flex-col h-[540px]">
		<div bind:this={chatContainer} class="flex-1 overflow-y-auto p-5 space-y-4 bg-muted/40">
			{#each messages as msg (msg.id)}
				<div class="flex gap-3 {msg.role === 'user' ? 'justify-end' : 'justify-start'}">
					{#if msg.role === 'assistant'}
						<div class="w-8 h-8 rounded-xl bg-primary text-white flex items-center justify-center shrink-0 mt-0.5 shadow-xs">
							<Bot class="w-4 h-4" />
						</div>
					{/if}

					<div class="max-w-[82%] space-y-2.5">
						<div class="rounded-2xl px-4 py-3 text-sm leading-relaxed whitespace-pre-line {
							msg.role === 'user'
								? 'bg-primary text-white rounded-tr-sm shadow-sm'
								: 'bg-background text-foreground border border-border/80 rounded-tl-sm shadow-2xs'
						}">
							{msg.content}
						</div>

						{#if msg.insights && msg.insights.length > 0}
							<div class="rounded-2xl bg-amber-50/80 border border-amber-200/70 p-3 space-y-1.5">
								<div class="flex items-center gap-1.5 text-[11px] font-bold text-amber-800">
									<Lightbulb class="w-3.5 h-3.5 text-amber-600" />
									<span>Quick Data Insights</span>
								</div>
								{#each msg.insights as ins}
									<p class="text-xs text-amber-900">• {ins}</p>
								{/each}
							</div>
						{/if}

						{#if msg.suggestions && msg.suggestions.length > 0 && msg.role === 'assistant'}
							<div class="flex flex-wrap gap-1.5">
								{#each msg.suggestions as sug}
									<button
										type="button"
										onclick={() => sendPrompt(sug)}
										disabled={sending}
										class="text-[11px] font-semibold px-2.5 py-1 rounded-full bg-violet-50 text-primary border border-violet-200/80 hover:bg-violet-100 transition-colors cursor-pointer"
									>
										{sug}
									</button>
								{/each}
							</div>
						{/if}

						<div class="text-[10px] text-muted-foreground {msg.role === 'user' ? 'text-right' : 'text-left'}">
							{msg.timestamp}
						</div>
					</div>

					{#if msg.role === 'user'}
						<div class="w-8 h-8 rounded-xl bg-muted text-foreground flex items-center justify-center shrink-0 mt-0.5">
							<User class="w-4 h-4" />
						</div>
					{/if}
				</div>
			{/each}

			{#if sending}
				<div class="flex items-center gap-3">
					<div class="w-8 h-8 rounded-xl bg-primary text-white flex items-center justify-center shrink-0">
						<Loader2 class="w-4 h-4 animate-spin" />
					</div>
					<div class="px-4 py-2.5 rounded-2xl bg-background border border-border text-xs font-semibold text-muted-foreground">
						Analyzing your store data...
					</div>
				</div>
			{/if}
		</div>

		<!-- Input bar -->
		<div class="p-4 bg-background border-t border-border/80 flex items-center gap-3">
			<input
				type="text"
				bind:value={inputMsg}
				onkeydown={handleKeydown}
				placeholder={vc.catalogLabels.aiInputPlaceholder}
				class="flex-1 h-11 px-4 rounded-xl bg-muted border border-border text-sm text-foreground outline-none focus:border-primary focus:bg-background transition-all"
			/>
			<Button
				onclick={() => sendPrompt()}
				disabled={sending || !inputMsg.trim()}
				class="h-11 px-5 rounded-xl bg-primary hover:bg-primary/90 text-white font-bold gap-2 shadow-sm shadow-primary/20"
			>
				{#if sending}
					<Loader2 class="w-4 h-4 animate-spin" />
				{:else}
					<Send class="w-4 h-4" />
				{/if}
				<span class="hidden sm:inline">Ask</span>
			</Button>
		</div>
	</div>
</div>
