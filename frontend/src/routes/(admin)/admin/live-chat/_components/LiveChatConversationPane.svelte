<script lang="ts">
	import { tick } from 'svelte';
	import { api } from '$lib/api';
	import { mediaUrl } from '$lib/utils/media-url';
	import { callStore } from '$lib/stores/call.svelte';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import type { LiveChatThread } from './LiveChatThreadList.svelte';
	import type { ServerLiveMessage } from '$lib/stores/copilot-live-sync';
	import {
		Bot,
		UserCheck,
		PhoneCall,
		Send,
		ImagePlus,
		CheckCircle2,
		RotateCcw,
		Loader2,
		MessageSquare,
		X
	} from 'lucide-svelte';

	let {
		thread = null,
		messages = [],
		loading = false,
		sending = false,
		onSendReply,
		onToggleAI,
		onToggleStatus
	}: {
		thread: LiveChatThread | null;
		messages: ServerLiveMessage[];
		loading?: boolean;
		sending?: boolean;
		onSendReply: (content: string, imageUrl?: string) => Promise<void>;
		onToggleAI: (aiEnabled: boolean) => Promise<void>;
		onToggleStatus: (status: 'open' | 'resolved') => Promise<void>;
	} = $props();

	let replyText = $state('');
	let attachedImageUrl = $state('');
	let uploading = $state(false);
	let toggling = $state(false);
	let scrollEl = $state<HTMLDivElement | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);

	$effect(() => {
		void messages.length;
		void thread?.id;
		void tick().then(() => {
			if (scrollEl) scrollEl.scrollTop = scrollEl.scrollHeight;
		});
	});

	async function handleSubmit(e?: SubmitEvent) {
		e?.preventDefault();
		if (!thread || sending) return;
		const text = replyText.trim();
		if (!text && !attachedImageUrl) return;
		const img = attachedImageUrl;
		replyText = '';
		attachedImageUrl = '';
		await onSendReply(text, img || undefined);
	}

	async function handleImagePick(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploading = true;
		try {
			const fd = new FormData();
			fd.append('file', file);
			const res = await api.upload<{ url: string }>('/upload?folder=live-chat', fd);
			if (res.success && res.data?.url) {
				attachedImageUrl = res.data.url;
			} else {
				toast.error('Image upload failed');
			}
		} catch {
			toast.error('Image upload failed');
		} finally {
			uploading = false;
			input.value = '';
		}
	}

	async function handleCallUser() {
		if (!thread) return;
		if (thread.user_id) {
			try {
				const targetType =
					thread.portal === 'merchant' || thread.portal === 'rider' ? thread.portal : 'customer';
				await callStore.startCall({
					target_user_id: thread.user_id,
					target_name: thread.merchant_name || thread.user_name || 'User',
					target_type: targetType,
					topic: `Live Chat (${thread.portal})`
				});
				return;
			} catch {
				// fallback to tel link
			}
		}
		if (thread.user_phone && typeof window !== 'undefined') {
			window.open(`tel:${thread.user_phone}`, '_self');
		} else {
			toast.info('No phone or account linked for this guest');
		}
	}

	function fmtTime(iso: string): string {
		if (!iso) return '';
		try {
			return new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
		} catch {
			return '';
		}
	}
</script>

<div class="flex flex-col h-full rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
	{#if !thread}
		<div class="flex-1 flex flex-col items-center justify-center p-8 text-center space-y-2">
			<span class="flex h-14 w-14 items-center justify-center rounded-2xl bg-indigo-50 dark:bg-indigo-950/60 text-[#5845eb]">
				<MessageSquare class="h-7 w-7" />
			</span>
			<h3 class="text-sm font-black text-slate-900 dark:text-white">Select a Live or AI Conversation</h3>
			<p class="max-w-sm text-xs text-slate-500 dark:text-slate-400">
				Monitor real-time Customer, Merchant &amp; Rider chats with Kazi AI, pause AI with 1 click, and reply directly into their open chat widget.
			</p>
		</div>
	{:else}
		<!-- Thread Header -->
		<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 border-b border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/40">
			<div class="min-w-0">
				<div class="flex flex-wrap items-center gap-2">
					<h3 class="text-sm font-black text-slate-900 dark:text-white truncate">
						{thread.user_name || 'Guest'}
					</h3>
					<span class="rounded-md bg-indigo-50 dark:bg-indigo-950/60 px-2 py-0.5 text-[10px] font-bold uppercase text-[#5845eb]">
						{thread.portal}
					</span>
					{#if thread.merchant_name}
						<span class="rounded-md bg-emerald-50 dark:bg-emerald-950/60 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
							{thread.merchant_name}
						</span>
					{/if}
					{#if thread.user_phone}
						<span class="text-[11px] font-mono text-slate-500">{thread.user_phone}</span>
					{/if}
				</div>
				<p class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
					{#if !thread.ai_enabled || thread.handled_by === 'human_admin'}
						<span class="font-bold text-emerald-600 dark:text-emerald-400">Human Takeover Active</span>
						{#if thread.assigned_admin_name} · {thread.assigned_admin_name}{/if}
					{:else}
						<span class="font-bold text-indigo-600 dark:text-indigo-400">Kazi AI Auto-Replying</span> · Replying below will pause AI if Auto-Pause is ON
					{/if}
				</p>
			</div>

			<div class="flex flex-wrap items-center gap-2">
				<!-- Per-Thread AI ON/OFF Switch -->
				<div class="flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-2.5 py-1.5">
					<span class="text-[11px] font-bold text-slate-700 dark:text-slate-200 flex items-center gap-1">
						<Bot class="h-3.5 w-3.5 text-[#5845eb]" /> AI Auto-Reply
					</span>
					<Switch
						checked={thread.ai_enabled && thread.handled_by !== 'human_admin'}
						disabled={toggling}
						onCheckedChange={async (val) => {
							toggling = true;
							try {
								await onToggleAI(val);
							} finally {
								toggling = false;
							}
						}}
					/>
				</div>

				{#if thread.user_id || thread.user_phone}
					<Button
						type="button"
						size="sm"
						variant="outline"
						onclick={handleCallUser}
						class="h-8 rounded-xl gap-1.5 text-xs font-bold border-emerald-200 text-emerald-700 hover:bg-emerald-50 dark:border-emerald-800 dark:text-emerald-300 cursor-pointer"
					>
						<PhoneCall class="h-3.5 w-3.5" /> Call
					</Button>
				{/if}

				<Button
					type="button"
					size="sm"
					variant="outline"
					onclick={() => onToggleStatus(thread.status === 'resolved' ? 'open' : 'resolved')}
					class="h-8 rounded-xl gap-1.5 text-xs font-bold cursor-pointer"
				>
					{#if thread.status === 'resolved'}
						<RotateCcw class="h-3.5 w-3.5" /> Reopen
					{:else}
						<CheckCircle2 class="h-3.5 w-3.5 text-emerald-600" /> Resolve
					{/if}
				</Button>
			</div>
		</div>

		<!-- Message Timeline -->
		<div bind:this={scrollEl} class="flex-1 overflow-y-auto p-4 space-y-3 bg-slate-50/40 dark:bg-slate-950/20">
			{#if loading && messages.length === 0}
				<div class="flex items-center justify-center gap-2 py-12 text-xs text-slate-400">
					<Loader2 class="h-4 w-4 animate-spin" /> Loading conversation...
				</div>
			{:else}
				{#each messages as m (m.id)}
					{@const isUser = m.sender_type === 'user' || m.role === 'user'}
					{@const isAdmin = m.sender_type === 'admin'}
					<div class="flex {isUser ? 'justify-start' : 'justify-end'}">
						<div class="max-w-[80%] space-y-1">
							<div class="flex items-center gap-1.5 text-[10px] font-bold {isUser ? 'justify-start text-slate-500' : 'justify-end'}">
								{#if isUser}
									<span>{m.sender_name || thread.user_name || 'User'}</span>
								{:else if isAdmin}
									<span class="inline-flex items-center gap-1 rounded-full bg-emerald-100 dark:bg-emerald-950/70 px-2 py-0.5 text-emerald-700 dark:text-emerald-300">
										<UserCheck class="h-3 w-3" /> {m.sender_name || 'Admin'}
									</span>
								{:else}
									<span class="inline-flex items-center gap-1 rounded-full bg-indigo-100 dark:bg-indigo-950/70 px-2 py-0.5 text-indigo-700 dark:text-indigo-300">
										<Bot class="h-3 w-3" /> Kazi AI
									</span>
								{/if}
								<span class="font-normal text-slate-400">{fmtTime(m.created_at)}</span>
							</div>

							<div class="rounded-2xl px-3.5 py-2.5 text-xs leading-relaxed whitespace-pre-wrap shadow-2xs {isUser
								? 'bg-white dark:bg-slate-800 text-slate-900 dark:text-white border border-slate-200/80 dark:border-slate-700 rounded-tl-sm'
								: isAdmin
									? 'bg-emerald-600 text-white rounded-tr-sm'
									: 'bg-[#5845eb] text-white rounded-tr-sm'}">
								{#if m.image_url}
									<img
										src={mediaUrl(m.image_url)}
										alt="Attachment"
										class="mb-2 max-h-48 rounded-xl object-cover border border-white/20"
									/>
								{/if}
								{m.content}
							</div>
						</div>
					</div>
				{/each}
			{/if}
		</div>

		<!-- Admin Live Reply Composer -->
		<form onsubmit={handleSubmit} class="p-3 border-t border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 space-y-2">
			{#if attachedImageUrl}
				<div class="inline-flex items-center gap-2 rounded-xl border border-slate-200 dark:border-slate-700 p-1.5 bg-slate-50 dark:bg-slate-950">
					<img src={mediaUrl(attachedImageUrl)} alt="Upload preview" class="h-10 w-10 rounded-lg object-cover" />
					<button
						type="button"
						onclick={() => (attachedImageUrl = '')}
						class="p-1 text-slate-400 hover:text-rose-600 cursor-pointer"
						aria-label="Remove attachment"
					>
						<X class="h-3.5 w-3.5" />
					</button>
				</div>
			{/if}

			<div class="flex items-center gap-2">
				<input
					bind:this={fileInput}
					type="file"
					accept="image/*"
					onchange={handleImagePick}
					class="hidden"
				/>
				<button
					type="button"
					disabled={uploading}
					onclick={() => fileInput?.click()}
					class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-slate-200 dark:border-slate-700 text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-800 cursor-pointer"
					title="Attach image"
				>
					{#if uploading}
						<Loader2 class="h-4 w-4 animate-spin" />
					{:else}
						<ImagePlus class="h-4 w-4" />
					{/if}
				</button>

				<input
					type="text"
					bind:value={replyText}
					placeholder="Reply directly into user's Kazi AI widget..."
					class="flex-1 h-9 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-950 px-3 text-xs text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5845eb]/40"
				/>

				<Button
					type="submit"
					size="sm"
					disabled={sending || (!replyText.trim() && !attachedImageUrl)}
					class="h-9 rounded-xl bg-[#5845eb] hover:bg-[#4937d6] text-white px-4 text-xs font-bold gap-1.5 cursor-pointer"
				>
					{#if sending}
						<Loader2 class="h-3.5 w-3.5 animate-spin" />
					{:else}
						<Send class="h-3.5 w-3.5" />
					{/if}
					Send Live
				</Button>
			</div>
		</form>
	{/if}
</div>
