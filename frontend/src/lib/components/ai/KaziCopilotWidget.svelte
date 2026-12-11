<script lang="ts">
	import { tick } from 'svelte';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { floatingSlot } from '$lib/actions/floating-slot';
	import { copilotStore, type CopilotPortal } from '$lib/stores/copilot.svelte';
	import CopilotActionCard from './CopilotActionCard.svelte';
	import { toast } from 'svelte-sonner';
	import {
		Sparkles,
		X,
		Send,
		ImagePlus,
		Loader2,
		Trash2,
		ArrowUpRight,
		Bot,
		User as UserIcon
	} from 'lucide-svelte';

	let {
		portal,
		docked = false
	}: {
		portal: CopilotPortal;
		docked?: boolean;
	} = $props();

	let inputText = $state('');
	let attachedImageUrl = $state('');
	let uploadingImage = $state(false);
	let fileInputEl = $state<HTMLInputElement | null>(null);
	let scrollContainer = $state<HTMLDivElement | null>(null);

	const messages = $derived(copilotStore.getMessages(portal));
	const currentPath = $derived(page.url.pathname);

	const portalLabel = $derived(
		portal === 'admin'
			? 'Admin Copilot'
			: portal === 'merchant'
				? 'Merchant Copilot'
				: portal === 'rider'
					? 'Rider Copilot'
					: 'KAZI AI Assistant'
	);

	const quickPrompts = $derived.by<string[]>(() => {
		const p = currentPath.toLowerCase();
		if (portal === 'merchant') {
			if (p.includes('/menu') || p.includes('/inventory')) {
				return [
					'Draft a new Chicken Korma product',
					'Show my top products & stock',
					'Pause orders for 30 min'
				];
			}
			if (p.includes('/payouts')) {
				return ['Check my payout balance', 'Show today store overview', 'Create a 10% voucher SAVE10'];
			}
			return [
				'Show my store overview & pending orders',
				'Pause orders for 30 min',
				'Draft a new product with AI'
			];
		}
		if (portal === 'admin') {
			if (p.includes('/orders') || p.includes('/bookings')) {
				return ["Show today's platform KPIs", 'How do I force-archive an order?', 'Look up an order'];
			}
			if (p.includes('/stores') || p.includes('/merchant')) {
				return ["Show today's platform KPIs", 'Where are merchant change requests?', 'Open commission rules'];
			}
			return ["Show today's platform KPIs", 'Open Dispatch Center', 'Where are pending approvals?'];
		}
		if (portal === 'rider') {
			return [
				'Show my earnings & COD cash',
				'Switch my status to online',
				'Where is the AI Demand Heatmap?'
			];
		}
		// customer
		if (p.includes('/pharmacy')) {
			return ['Find pharmacy stores near me', 'How do I upload a prescription?', 'Show my vouchers'];
		}
		if (p.includes('/orders')) {
			return ['Track my active order', 'Show my available vouchers', 'Find food deals near me'];
		}
		return ['Track my active order', 'Show my available vouchers', 'Find biryani near me'];
	});

	$effect(() => {
		void messages.length;
		void copilotStore.loading;
		if (copilotStore.isOpen) {
			void tick().then(() => {
				if (scrollContainer) {
					scrollContainer.scrollTop = scrollContainer.scrollHeight;
				}
			});
		}
	});

	async function handleImagePick(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		if (!file.type.startsWith('image/')) {
			toast.error('Please choose a valid image file');
			return;
		}
		uploadingImage = true;
		try {
			const form = new FormData();
			form.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=ai-copilot', form);
			if (res.success && res.data?.url) {
				attachedImageUrl = res.data.url;
				toast.success('Photo attached');
			} else {
				toast.error(res.message || 'Image upload failed');
			}
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Image upload failed');
		} finally {
			uploadingImage = false;
			if (fileInputEl) fileInputEl.value = '';
		}
	}

	async function handleSend(promptOverride?: string) {
		const text = (promptOverride ?? inputText).trim();
		const img = attachedImageUrl.trim();
		if (!text && !img) return;
		if (!promptOverride) {
			inputText = '';
			attachedImageUrl = '';
		}
		await copilotStore.sendMessage(text, portal, currentPath, img || undefined);
	}
</script>

<!-- Floating Launcher FAB -->
{#if !copilotStore.isOpen}
	{#if docked}
		<button
			use:floatingSlot={{ order: 12 }}
			type="button"
			onclick={() => copilotStore.open()}
			aria-label="Open KAZI AI Copilot"
			title={portalLabel}
			class="h-12 px-4 rounded-full bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white shadow-lg shadow-[#5B4DFF]/30 flex items-center gap-2 text-xs font-extrabold transition-all active:scale-95 cursor-pointer"
		>
			<Sparkles class="w-4 h-4" />
			<span class="hidden sm:inline">KAZI AI</span>
		</button>
	{:else}
		<button
			type="button"
			onclick={() => copilotStore.open()}
			aria-label="Open KAZI AI Copilot"
			title={portalLabel}
			class="fixed bottom-[calc(5.25rem+env(safe-area-inset-bottom))] right-4 lg:bottom-6 lg:right-6 z-40 h-12 px-4 rounded-full bg-gradient-to-r from-[#5B4DFF] to-indigo-600 hover:from-[#493CE8] hover:to-indigo-700 text-white shadow-lg shadow-[#5B4DFF]/30 flex items-center gap-2 text-xs font-extrabold transition-all active:scale-95 cursor-pointer print:hidden"
		>
			<Sparkles class="w-4 h-4" />
			<span class="hidden sm:inline">Copilot</span>
		</button>
	{/if}
{/if}

<!-- Responsive Slide-Over Drawer (Desktop) / Bottom Sheet (Mobile) -->
{#if copilotStore.isOpen}
	<!-- Backdrop -->
	<button
		type="button"
		aria-label="Close Copilot"
		onclick={() => copilotStore.close()}
		class="fixed inset-0 z-[59] bg-slate-950/40 backdrop-blur-[2px] cursor-default print:hidden"
	></button>

	<aside
		role="dialog"
		aria-label={portalLabel}
		class="fixed inset-x-0 bottom-0 h-[82vh] sm:inset-y-0 sm:left-auto sm:right-0 sm:h-full sm:w-[420px] z-[60] bg-white dark:bg-slate-950 border-t sm:border-t-0 sm:border-l border-slate-200 dark:border-slate-800 rounded-t-3xl sm:rounded-none shadow-2xl flex flex-col overflow-hidden print:hidden"
	>
		<!-- Header -->
		<div class="px-4 py-3.5 border-b border-slate-200/80 dark:border-slate-800 flex items-center justify-between gap-2 bg-gradient-to-r from-[#5B4DFF]/8 via-white to-white dark:from-[#5B4DFF]/15 dark:via-slate-950 dark:to-slate-950 shrink-0">
			<div class="flex items-center gap-2.5 min-w-0">
				<div class="w-9 h-9 rounded-2xl bg-gradient-to-br from-[#5B4DFF] to-indigo-600 text-white flex items-center justify-center shadow-sm shrink-0">
					<Sparkles class="w-4.5 h-4.5" />
				</div>
				<div class="min-w-0">
					<h2 class="text-sm font-black text-slate-900 dark:text-white truncate">{portalLabel}</h2>
					<p class="text-[11px] text-slate-500 dark:text-slate-400 truncate">
						English &amp; বাংলা • Safe Confirm Mode
					</p>
				</div>
			</div>
			<div class="flex items-center gap-1 shrink-0">
				{#if messages.length > 0}
					<button
						type="button"
						onclick={() => copilotStore.clearPortal(portal)}
						title="Clear conversation"
						aria-label="Clear conversation"
						class="w-8 h-8 rounded-xl text-slate-400 hover:text-rose-600 hover:bg-rose-50 dark:hover:bg-rose-500/10 flex items-center justify-center transition-colors cursor-pointer"
					>
						<Trash2 class="w-4 h-4" />
					</button>
				{/if}
				<button
					type="button"
					onclick={() => copilotStore.close()}
					aria-label="Close Copilot"
					class="w-8 h-8 rounded-xl text-slate-400 hover:text-slate-900 dark:hover:text-white hover:bg-slate-100 dark:hover:bg-slate-800 flex items-center justify-center transition-colors cursor-pointer"
				>
					<X class="w-4.5 h-4.5" />
				</button>
			</div>
		</div>

		<!-- Messages Scroll Area -->
		<div bind:this={scrollContainer} class="flex-1 overflow-y-auto p-4 space-y-4">
			{#if messages.length === 0}
				<div class="py-6 text-center space-y-4">
					<div class="w-12 h-12 rounded-2xl bg-indigo-50 dark:bg-indigo-500/15 text-[#5B4DFF] flex items-center justify-center mx-auto">
						<Bot class="w-6 h-6" />
					</div>
					<div class="space-y-1 px-2">
						<h3 class="text-sm font-black text-slate-900 dark:text-white">
							How can I help you today?
						</h3>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							Ask questions in English or বাংলা, look up live data, or prepare actions — nothing changes until you click Confirm.
						</p>
					</div>

					<div class="space-y-1.5 text-left pt-2">
						<p class="text-[10px] font-bold uppercase tracking-wider text-slate-400 px-1">
							Suggested for this page
						</p>
						<div class="flex flex-col gap-1.5">
							{#each quickPrompts as qp (qp)}
								<button
									type="button"
									onclick={() => void handleSend(qp)}
									class="w-full text-left px-3.5 py-2.5 rounded-xl border border-slate-200/90 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900 hover:border-[#5B4DFF]/50 hover:bg-indigo-50/40 dark:hover:bg-indigo-500/10 text-xs font-semibold text-slate-700 dark:text-slate-200 flex items-center justify-between gap-2 transition-colors cursor-pointer"
								>
									<span>{qp}</span>
									<ArrowUpRight class="w-3.5 h-3.5 text-[#5B4DFF] shrink-0" />
								</button>
							{/each}
						</div>
					</div>
				</div>
			{:else}
				{#each messages as msg (msg.id)}
					<div class="flex items-start gap-2.5 {msg.role === 'user' ? 'flex-row-reverse' : ''}">
						<div
							class="w-7 h-7 rounded-xl flex items-center justify-center shrink-0 mt-0.5 {msg.role === 'user'
								? 'bg-slate-900 dark:bg-white text-white dark:text-slate-900'
								: 'bg-indigo-50 dark:bg-indigo-500/20 text-[#5B4DFF]'}"
						>
							{#if msg.role === 'user'}
								<UserIcon class="w-3.5 h-3.5" />
							{:else}
								<Bot class="w-3.5 h-3.5" />
							{/if}
						</div>

						<div class="min-w-0 max-w-[85%] space-y-2">
							<div
								class="rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed whitespace-pre-wrap break-words {msg.role === 'user'
									? 'bg-[#5B4DFF] text-white rounded-tr-sm'
									: 'bg-slate-100 dark:bg-slate-900 text-slate-800 dark:text-slate-100 border border-slate-200/70 dark:border-slate-800 rounded-tl-sm'}"
							>
								{#if msg.imageUrl}
									<img
										src={mediaUrl(msg.imageUrl)}
										alt="Attached"
										class="w-full max-h-36 object-cover rounded-xl mb-2 border border-white/20"
									/>
								{/if}
								{msg.content}
							</div>

							<!-- Navigation Deep-Link Chips -->
							{#if msg.navChips && msg.navChips.length > 0}
								<div class="flex flex-wrap gap-1.5">
									{#each msg.navChips as chip (chip.href)}
										<a
											href={chip.href}
											onclick={() => copilotStore.close()}
											class="inline-flex items-center gap-1 px-2.5 py-1 rounded-xl border border-indigo-200 dark:border-indigo-800 bg-indigo-50/70 dark:bg-indigo-500/15 text-[11px] font-bold text-[#5B4DFF] dark:text-indigo-300 hover:bg-indigo-100 transition-colors"
										>
											<span>{chip.label}</span>
											<ArrowUpRight class="w-3 h-3" />
										</a>
									{/each}
								</div>
							{/if}

							<!-- Structured Confirmation Cards -->
							{#if msg.confirmationCards && msg.confirmationCards.length > 0}
								<div class="space-y-2">
									{#each msg.confirmationCards as card (card.action_id)}
										<CopilotActionCard
											{card}
											busy={copilotStore.busyActionId === card.action_id}
											onConfirm={(c) => copilotStore.confirmAction(portal, c)}
											onCancel={(id) => copilotStore.cancelAction(portal, id)}
											onNavigate={() => copilotStore.close()}
										/>
									{/each}
								</div>
							{/if}
						</div>
					</div>
				{/each}

				{#if copilotStore.loading}
					<div class="flex items-center gap-2 text-xs text-slate-500 dark:text-slate-400 pl-1">
						<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
						<span>Thinking...</span>
					</div>
				{/if}
			{/if}
		</div>

		<!-- Composer Footer -->
		<form
			onsubmit={(e) => {
				e.preventDefault();
				void handleSend();
			}}
			class="p-3 border-t border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-950 space-y-2 shrink-0 pb-[max(0.75rem,env(safe-area-inset-bottom))]"
		>
			{#if attachedImageUrl}
				<div class="flex items-center gap-2 px-2.5 py-1.5 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-800">
					<img
						src={mediaUrl(attachedImageUrl)}
						alt="Attached preview"
						class="w-9 h-9 rounded-lg object-cover border border-slate-200 dark:border-slate-700"
					/>
					<span class="text-[11px] font-semibold text-slate-600 dark:text-slate-300 truncate flex-1">
						Photo attached
					</span>
					<button
						type="button"
						onclick={() => (attachedImageUrl = '')}
						class="text-slate-400 hover:text-rose-600 cursor-pointer"
						aria-label="Remove attached photo"
					>
						<X class="w-3.5 h-3.5" />
					</button>
				</div>
			{/if}

			<div class="flex items-center gap-2">
				<input
					bind:this={fileInputEl}
					type="file"
					accept="image/*"
					class="hidden"
					onchange={handleImagePick}
				/>
				<button
					type="button"
					disabled={uploadingImage || copilotStore.loading}
					onclick={() => fileInputEl?.click()}
					title="Attach photo"
					aria-label="Attach photo"
					class="w-10 h-10 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-slate-500 hover:text-[#5B4DFF] hover:border-[#5B4DFF]/50 flex items-center justify-center shrink-0 transition-colors cursor-pointer disabled:opacity-50"
				>
					{#if uploadingImage}
						<Loader2 class="w-4 h-4 animate-spin text-[#5B4DFF]" />
					{:else}
						<ImagePlus class="w-4 h-4" />
					{/if}
				</button>

				<input
					type="text"
					bind:value={inputText}
					placeholder="Ask KAZI Copilot (English / বাংলা)..."
					disabled={copilotStore.loading}
					class="flex-1 min-w-0 h-10 px-3.5 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-900 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
				/>

				<button
					type="submit"
					disabled={copilotStore.loading || (!inputText.trim() && !attachedImageUrl)}
					aria-label="Send message"
					class="w-10 h-10 rounded-xl bg-[#5B4DFF] hover:bg-[#493CE8] text-white flex items-center justify-center shrink-0 transition-colors cursor-pointer disabled:opacity-50"
				>
					<Send class="w-4 h-4" />
				</button>
			</div>
		</form>
	</aside>
{/if}
