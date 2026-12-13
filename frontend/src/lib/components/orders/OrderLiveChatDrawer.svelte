<script lang="ts">
	import { onMount, onDestroy, tick } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { ws } from '$lib/stores/ws.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { toast } from 'svelte-sonner';
	import { MessageCircle, Send, Camera, X, Lock, Loader2 } from 'lucide-svelte';

	interface ChatMessage {
		id: string;
		order_id: string;
		sender_id: string;
		sender_role: 'customer' | 'rider' | 'merchant' | 'admin' | string;
		sender_name: string;
		message: string;
		image_url: string;
		created_at: string;
	}

	let {
		orderId,
		orderNumber = '',
		roleHint = 'customer'
	}: {
		orderId: string;
		orderNumber?: string;
		roleHint?: 'customer' | 'rider' | 'merchant' | 'admin';
	} = $props();

	let isBn = $derived(i18n.isBangla);
	let open = $state(false);
	let loading = $state(false);
	let sending = $state(false);
	let uploadingPhoto = $state(false);
	let readOnly = $state(false);
	let messages = $state<ChatMessage[]>([]);
	let draft = $state('');
	let unreadCount = $state(0);
	let previewImage = $state<string | null>(null);
	let scrollContainer = $state<HTMLDivElement | null>(null);
	let photoInput = $state<HTMLInputElement | null>(null);

	let pollTimer: ReturnType<typeof setInterval> | null = null;
	let unsubWs: (() => void) | null = null;
	let lastLoadedOrderId = '';
	let pollStopped = $state(false);

	const quickReplies = $derived(
		roleHint === 'rider'
			? [
					t('ui_order_picked_up'),
					t('ui_i_m_on_the_way'),
					t('ui_i_m_at_your_gate'),
					t('ui_could_you_confirm_the_gate')
				]
			: [
					t('ui_please_leave_at_the_door'),
					t('ui_i_m_coming_downstairs'),
					t('ui_please_don_t_ring_the_bell'),
					t('ui_please_come_to_the_main_gate')
				]
	);

	async function scrollToBottom() {
		await tick();
		if (scrollContainer) {
			scrollContainer.scrollTop = scrollContainer.scrollHeight;
		}
	}

	async function loadMessages(silent = false) {
		if (!orderId || !auth.isLoggedIn || !auth.token) return;
		if (silent && pollStopped) return;
		if (!silent) loading = true;
		try {
			const res = await api.get<{
				messages: ChatMessage[];
				read_only: boolean;
			}>(`/orders/${orderId}/chat`);
			if (res.success && res.data) {
				pollStopped = false;
				const incoming = Array.isArray(res.data.messages) ? res.data.messages : [];
				const prevCount = messages.length;
				messages = incoming;
				readOnly = Boolean(res.data.read_only);
				if (open) {
					unreadCount = 0;
					if (incoming.length > prevCount) void scrollToBottom();
				} else if (prevCount > 0 && incoming.length > prevCount) {
					const newForeign = incoming
						.slice(prevCount)
						.filter((m) => m.sender_id !== auth.user?.id).length;
					if (newForeign > 0) unreadCount += newForeign;
				}
			}
		} catch (err) {
			if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
				pollStopped = true;
				if (pollTimer) {
					clearInterval(pollTimer);
					pollTimer = null;
				}
			}
		} finally {
			if (!silent) loading = false;
		}
	}

	async function sendMessage(textOverride?: string, imageUrl = '') {
		const text = (textOverride ?? draft).trim();
		if ((!text && !imageUrl) || sending || readOnly) return;
		sending = true;
		try {
			const res = await api.post<ChatMessage>(`/orders/${orderId}/chat`, {
				message: text,
				image_url: imageUrl
			});
			if (res.success && res.data) {
				if (textOverride === undefined) draft = '';
				if (!messages.some((m) => m.id === res.data!.id)) {
					messages = [...messages, res.data];
				}
				void scrollToBottom();
			} else {
				toast.error(res.message || (t('ui_could_not_send_message')));
			}
		} catch (e: any) {
			toast.error(e?.message || (t('ui_could_not_send_message')));
		} finally {
			sending = false;
		}
	}

	async function handlePhotoUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || uploadingPhoto || readOnly) return;
		uploadingPhoto = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const upRes = await api.upload<{ url: string }>('/upload?folder=order-chat', fd);
			if (upRes.success && upRes.data?.url) {
				await sendMessage('', upRes.data.url);
			} else {
				toast.error(upRes.message || (t('ui_photo_upload_failed')));
			}
		} catch {
			toast.error(t('ui_photo_upload_failed'));
		} finally {
			uploadingPhoto = false;
			input.value = '';
		}
	}

	function openDrawer() {
		open = true;
		unreadCount = 0;
		void loadMessages().then(() => scrollToBottom());
	}

	function formatTime(iso: string): string {
		try {
			return new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
		} catch {
			return '';
		}
	}

	function roleBadgeLabel(r: string): string {
		switch (r) {
			case 'rider':
				return t('ord_rider_assigned_label');
			case 'merchant':
				return t('store');
			case 'admin':
				return t('support');
			default:
				return t('p4_customer');
		}
	}

	$effect(() => {
		if (orderId && orderId !== lastLoadedOrderId && auth.isLoggedIn && auth.token) {
			lastLoadedOrderId = orderId;
			pollStopped = false;
			messages = [];
			unreadCount = 0;
			void loadMessages(true);
		}
	});

	onMount(() => {
		unsubWs = ws.on('ORDER_CHAT', (ev: any) => {
			if (!ev || ev.order_id !== orderId) return;
			const msg = ev.data as ChatMessage | undefined;
			if (!msg || !msg.id) return;
			if (!messages.some((m) => m.id === msg.id)) {
				messages = [...messages, msg];
				if (open) {
					void scrollToBottom();
				} else if (msg.sender_id !== auth.user?.id) {
					unreadCount += 1;
				}
			}
		});

		pollTimer = setInterval(() => {
			if (auth.isLoggedIn && auth.token && orderId && !pollStopped) {
				void loadMessages(true);
			}
		}, 4500);
	});

	onDestroy(() => {
		unsubWs?.();
		if (pollTimer) clearInterval(pollTimer);
	});
</script>

{#if auth.isLoggedIn}
	<button
		type="button"
		onclick={openDrawer}
		class="relative inline-flex h-9 items-center gap-1.5 rounded-xl bg-sky-600 hover:bg-sky-700 text-white px-3.5 text-xs font-black shadow-xs cursor-pointer transition-colors"
	>
		<MessageCircle class="w-3.5 h-3.5" />
		<span>{t('ui_order_chat')}</span>
		{#if unreadCount > 0}
			<span
				class="ml-0.5 min-w-[18px] h-[18px] px-1 rounded-full bg-amber-400 text-slate-950 text-[10px] font-black inline-flex items-center justify-center animate-bounce"
			>
				{unreadCount}
			</span>
		{:else if messages.length > 0}
			<span class="ml-0.5 px-1.5 rounded-full bg-white/20 text-[10px] font-bold">
				{messages.length}
			</span>
		{/if}
	</button>
{/if}

{#if open}
	<!-- Backdrop -->
	<div
		class="fixed inset-0 z-[95] bg-black/50 backdrop-blur-xs flex items-end sm:items-center justify-center p-0 sm:p-4"
		role="dialog"
		aria-modal="true"
	>
		<div
			class="w-full sm:max-w-md h-[82vh] sm:h-[580px] rounded-t-3xl sm:rounded-3xl bg-white dark:bg-[#071913] border border-slate-200 dark:border-emerald-500/30 shadow-2xl flex flex-col overflow-hidden animate-in slide-in-from-bottom-4 duration-200"
		>
			<!-- Header -->
			<div class="px-4 py-3.5 bg-gradient-to-r from-[#04110D] to-emerald-950 text-white flex items-center justify-between gap-2 shrink-0">
				<div class="min-w-0">
					<div class="flex items-center gap-2">
						<span class="w-2 h-2 rounded-full bg-[#00EB79] animate-pulse"></span>
						<h3 class="text-sm font-black truncate">
							{t('ui_live_order_chat')}
							{orderNumber ? ` · #${orderNumber}` : ''}
						</h3>
					</div>
					<p class="text-[11px] text-emerald-200/80 truncate">
						{t('ui_customer_rider_store_messages_gate_photos')}
					</p>
				</div>
				<button
					type="button"
					onclick={() => (open = false)}
					class="w-8 h-8 rounded-full bg-white/10 hover:bg-white/20 text-white flex items-center justify-center cursor-pointer shrink-0"
					aria-label="Close chat"
				>
					<X class="w-4 h-4" />
				</button>
			</div>

			<!-- Message Stream -->
			<div bind:this={scrollContainer} class="flex-1 overflow-y-auto p-4 space-y-3 bg-slate-50 dark:bg-[#04110D]/70">
				{#if loading && messages.length === 0}
					<div class="py-12 text-center text-xs text-slate-400">
						<Loader2 class="w-5 h-5 animate-spin mx-auto mb-2 text-emerald-500" />
						{t('ui_loading_chat')}
					</div>
				{:else if messages.length === 0}
					<div class="py-10 text-center space-y-1.5">
						<MessageCircle class="w-8 h-8 text-slate-300 dark:text-slate-600 mx-auto" />
						<p class="text-xs font-bold text-slate-600 dark:text-slate-300">
							{t('ui_no_messages_yet')}
						</p>
						<p class="text-[11px] text-slate-400">
							{t('ui_tap_a_quick_reply_below_or_send_a_gate_loc')}
						</p>
					</div>
				{:else}
					{#each messages as m (m.id)}
						{@const isMine = m.sender_id === auth.user?.id || m.sender_role === roleHint}
						<div class="flex flex-col {isMine ? 'items-end' : 'items-start'}">
							<div class="flex items-center gap-1.5 mb-1 px-1">
								<span class="text-[10px] font-bold text-slate-500 dark:text-slate-400">
									{m.sender_name}
								</span>
								<span class="px-1.5 py-0.2 rounded bg-emerald-500/15 text-emerald-700 dark:text-[#00EB79] text-[9px] font-black uppercase">
									{roleBadgeLabel(m.sender_role)}
								</span>
							</div>
							<div
								class="max-w-[82%] rounded-2xl px-3.5 py-2.5 text-xs shadow-2xs space-y-2 {isMine
									? 'bg-emerald-600 text-white rounded-br-sm'
									: 'bg-white dark:bg-slate-800 text-slate-800 dark:text-slate-100 border border-slate-200/80 dark:border-white/10 rounded-bl-sm'}"
							>
								{#if m.image_url}
									<button
										type="button"
										onclick={() => (previewImage = m.image_url)}
										class="block rounded-xl overflow-hidden border border-black/10 cursor-pointer"
									>
										<img src={m.image_url} alt="Order chat attachment" class="max-h-44 w-auto object-cover" />
									</button>
								{/if}
								{#if m.message}
									<p class="leading-relaxed whitespace-pre-wrap break-words font-medium">{m.message}</p>
								{/if}
							</div>
							<span class="text-[9px] text-slate-400 mt-0.5 px-1 font-mono">
								{formatTime(m.created_at)}
							</span>
						</div>
					{/each}
				{/if}
			</div>

			<!-- Quick Replies & Input Bar -->
			{#if readOnly}
				<div class="p-3.5 border-t border-slate-200 dark:border-white/10 bg-slate-100 dark:bg-white/5 text-center text-xs font-bold text-slate-500 flex items-center justify-center gap-1.5 shrink-0">
					<Lock class="w-3.5 h-3.5" />
					<span>
						{t('ui_order_completed_chat_is_now_read_only')}
					</span>
				</div>
			{:else}
				<div class="border-t border-slate-200 dark:border-white/10 bg-white dark:bg-[#071913] p-3 space-y-2.5 shrink-0">
					<!-- 1-Tap Quick Reply Chips -->
					<div class="flex items-center gap-1.5 overflow-x-auto pb-1 no-scrollbar">
						{#each quickReplies as chip}
							<button
								type="button"
								onclick={() => sendMessage(chip)}
								disabled={sending}
								class="shrink-0 px-2.5 py-1 rounded-full border border-emerald-200 dark:border-emerald-500/30 bg-emerald-50 dark:bg-emerald-500/10 hover:bg-emerald-100 text-emerald-800 dark:text-[#00EB79] text-[11px] font-bold cursor-pointer transition-colors"
							>
								{chip}
							</button>
						{/each}
					</div>

					<form
						onsubmit={(e) => {
							e.preventDefault();
							void sendMessage();
						}}
						class="flex items-center gap-2"
					>
						<input
							bind:this={photoInput}
							type="file"
							accept="image/*"
							capture="environment"
							onchange={handlePhotoUpload}
							class="hidden"
						/>
						<button
							type="button"
							onclick={() => photoInput?.click()}
							disabled={uploadingPhoto}
							title={t('ui_send_photo')}
							class="w-10 h-10 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/5 hover:bg-slate-100 text-slate-700 dark:text-slate-200 flex items-center justify-center shrink-0 cursor-pointer disabled:opacity-50"
						>
							{#if uploadingPhoto}
								<Loader2 class="w-4 h-4 animate-spin text-emerald-500" />
							{:else}
								<Camera class="w-4 h-4" />
							{/if}
						</button>

						<input
							type="text"
							bind:value={draft}
							placeholder={t('ui_type_a_message')}
							class="flex-1 h-10 px-3.5 rounded-xl border border-slate-200 dark:border-white/15 bg-slate-50 dark:bg-white/5 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#00EB79]"
						/>

						<button
							type="submit"
							disabled={sending || !draft.trim()}
							class="h-10 px-4 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] text-xs font-black flex items-center justify-center gap-1 shrink-0 cursor-pointer disabled:opacity-50"
						>
							<Send class="w-3.5 h-3.5" />
						</button>
					</form>
				</div>
			{/if}
		</div>
	</div>
{/if}

{#if previewImage}
	<div
		class="fixed inset-0 z-[100] bg-black/85 flex items-center justify-center p-4"
		onclick={() => (previewImage = null)}
		role="button"
		tabindex="0"
		onkeydown={(e) => e.key === 'Escape' && (previewImage = null)}
	>
		<img src={previewImage} alt="Full size chat attachment" class="max-h-[88vh] max-w-full rounded-2xl shadow-2xl" />
	</div>
{/if}
