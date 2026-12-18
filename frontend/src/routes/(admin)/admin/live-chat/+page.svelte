<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { api, ApiError } from '$lib/api';
	import { subscribeLiveChatWS, type ServerLiveMessage } from '$lib/stores/copilot-live-sync';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import { MessageSquare, Ticket, RefreshCw } from 'lucide-svelte';
	import LiveChatPolicyBar, { type LiveChatPolicy } from './_components/LiveChatPolicyBar.svelte';
	import LiveChatThreadList, { type LiveChatThread } from './_components/LiveChatThreadList.svelte';
	import LiveChatConversationPane from './_components/LiveChatConversationPane.svelte';

	let policy = $state<LiveChatPolicy>({
		ai_auto_reply_customer: true,
		ai_auto_reply_merchant: true,
		ai_auto_reply_rider: true,
		auto_pause_ai_on_admin_reply: true,
		human_wait_reply: ''
	});
	let savingPolicy = $state(false);

	let threads = $state<LiveChatThread[]>([]);
	let summary = $state<Record<string, { open: number; unread: number }>>({
		customer: { open: 0, unread: 0 },
		merchant: { open: 0, unread: 0 },
		rider: { open: 0, unread: 0 }
	});
	let loadingThreads = $state(true);
	let portalFilter = $state('all');
	let statusFilter = $state('open');
	let searchQuery = $state('');

	let selectedThread = $state<LiveChatThread | null>(null);
	let messages = $state<ServerLiveMessage[]>([]);
	let loadingMessages = $state(false);
	let sendingReply = $state(false);

	let unsubWS: (() => void) | null = null;
	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	async function loadSettings() {
		try {
			const res = await api.get<LiveChatPolicy>('/admin/live-chat/settings');
			if (res.success && res.data) policy = res.data;
		} catch {
			// non-blocking
		}
	}

	async function updatePolicy(patch: Partial<LiveChatPolicy>) {
		const next = { ...policy, ...patch };
		policy = next;
		savingPolicy = true;
		try {
			const res = await api.put<LiveChatPolicy>('/admin/live-chat/settings', next);
			if (res.success && res.data) {
				policy = res.data;
				toast.success('Live chat AI policy updated');
			} else {
				toast.error(res.message || 'Could not update policy');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Could not update policy');
		} finally {
			savingPolicy = false;
		}
	}

	async function loadThreads(silent = false) {
		if (!silent) loadingThreads = true;
		try {
			const params = new URLSearchParams({
				portal: portalFilter,
				status: statusFilter
			});
			if (searchQuery.trim()) params.set('q', searchQuery.trim());
			const res = await api.get<{
				threads: LiveChatThread[];
				summary: Record<string, { open: number; unread: number }>;
			}>(`/admin/live-chat/threads?${params.toString()}`);
			if (res.success && res.data) {
				threads = Array.isArray(res.data.threads) ? res.data.threads : [];
				if (res.data.summary) summary = res.data.summary;
				if (selectedThread) {
					const fresh = threads.find((t) => t.id === selectedThread?.id);
					if (fresh) selectedThread = { ...selectedThread, ...fresh };
				}
			}
		} catch {
			if (!silent) toast.error('Failed to load live chat threads');
		} finally {
			loadingThreads = false;
		}
	}

	async function selectThread(thread: LiveChatThread) {
		selectedThread = thread;
		loadingMessages = true;
		try {
			const res = await api.get<{ thread: LiveChatThread; messages: ServerLiveMessage[] }>(
				`/admin/live-chat/threads/${thread.id}`
			);
			if (res.success && res.data) {
				selectedThread = res.data.thread;
				messages = Array.isArray(res.data.messages) ? res.data.messages : [];
				threads = threads.map((t) => (t.id === thread.id ? { ...t, unread_admin_count: 0 } : t));
			}
		} catch {
			toast.error('Failed to load conversation');
		} finally {
			loadingMessages = false;
		}
	}

	async function sendReply(content: string, imageUrl?: string) {
		if (!selectedThread || sendingReply) return;
		sendingReply = true;
		try {
			const res = await api.post<{ thread: LiveChatThread; message: ServerLiveMessage }>(
				`/admin/live-chat/threads/${selectedThread.id}/reply`,
				{ content, image_url: imageUrl }
			);
			if (res.success && res.data) {
				selectedThread = res.data.thread;
				if (res.data.message && !messages.some((m) => m.id === res.data!.message.id)) {
					messages = [...messages, res.data.message];
				}
				void loadThreads(true);
			} else {
				toast.error(res.message || 'Could not send reply');
			}
		} catch (err) {
			toast.error(err instanceof ApiError ? err.message : 'Could not send reply');
		} finally {
			sendingReply = false;
		}
	}

	async function toggleThreadAI(aiEnabled: boolean) {
		if (!selectedThread) return;
		try {
			const res = await api.put<LiveChatThread>(
				`/admin/live-chat/threads/${selectedThread.id}/control`,
				{ ai_enabled: aiEnabled }
			);
			if (res.success && res.data) {
				selectedThread = res.data;
				threads = threads.map((t) => (t.id === res.data!.id ? res.data! : t));
				toast.success(aiEnabled ? 'Kazi AI resumed for this chat' : 'AI paused — Human Takeover active');
			}
		} catch {
			toast.error('Could not update AI mode');
		}
	}

	async function toggleThreadStatus(status: 'open' | 'resolved') {
		if (!selectedThread) return;
		try {
			const res = await api.put<LiveChatThread>(
				`/admin/live-chat/threads/${selectedThread.id}/control`,
				{ status }
			);
			if (res.success && res.data) {
				selectedThread = res.data;
				toast.success(status === 'resolved' ? 'Conversation resolved' : 'Conversation reopened');
				void loadThreads(true);
			}
		} catch {
			toast.error('Could not update status');
		}
	}

	$effect(() => {
		const _q = searchQuery;
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => void loadThreads(true), 250);
	});

	onMount(() => {
		void loadSettings();
		void loadThreads();
		unsubWS = subscribeLiveChatWS((ev) => {
			if (selectedThread && ev.conversation_id === selectedThread.id) {
				selectedThread = {
					...selectedThread,
					ai_enabled: ev.ai_enabled,
					handled_by: ev.handled_by,
					assigned_admin_name: ev.assigned_admin || selectedThread.assigned_admin_name,
					status: ev.status || selectedThread.status
				};
				if (ev.message && !messages.some((m) => m.id === ev.message!.id)) {
					messages = [...messages, ev.message];
				}
			}
			void loadThreads(true);
		});
	});

	onDestroy(() => {
		unsubWS?.();
		if (searchTimer) clearTimeout(searchTimer);
	});
</script>

<svelte:head>
	<title>Live &amp; AI Chat Control Center | KAZI Admin</title>
</svelte:head>

<div class="space-y-4">
	<div class="flex flex-wrap items-center justify-between gap-3">
		<div>
			<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight">
				Unified Live &amp; AI Chat Control Center
			</h1>
			<p class="text-xs text-slate-500 dark:text-slate-400">
				Monitor real-time Customer, Merchant &amp; Rider Kazi AI chats, toggle AI ON/OFF, and jump in live.
			</p>
		</div>

		<div class="flex items-center gap-2">
			<div class="inline-flex rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-1">
				<span class="inline-flex items-center gap-1.5 rounded-lg bg-[#5845eb] px-3 py-1.5 text-xs font-bold text-white">
					<MessageSquare class="h-3.5 w-3.5" /> Live &amp; AI Chat
				</span>
				<a
					href="/admin/support-tickets"
					class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-bold text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
				>
					<Ticket class="h-3.5 w-3.5" /> Support Tickets
				</a>
			</div>

			<Button
				type="button"
				size="sm"
				variant="outline"
				onclick={() => void loadThreads()}
				class="h-9 rounded-xl gap-1.5 text-xs font-bold cursor-pointer"
			>
				<RefreshCw class="h-3.5 w-3.5 {loadingThreads ? 'animate-spin' : ''}" /> Refresh
			</Button>
		</div>
	</div>

	<LiveChatPolicyBar {policy} saving={savingPolicy} onToggle={updatePolicy} />

	<div class="grid grid-cols-1 lg:grid-cols-12 gap-4 h-[calc(100vh-290px)] min-h-[520px]">
		<div class="lg:col-span-4 xl:col-span-4 h-full min-h-0">
			<LiveChatThreadList
				{threads}
				selectedId={selectedThread?.id || ''}
				loading={loadingThreads}
				{portalFilter}
				{statusFilter}
				bind:searchQuery
				{summary}
				onPortalChange={(p) => {
					portalFilter = p;
					void loadThreads();
				}}
				onStatusChange={(s) => {
					statusFilter = s;
					void loadThreads();
				}}
				onSelect={selectThread}
			/>
		</div>
		<div class="lg:col-span-8 xl:col-span-8 h-full min-h-0">
			<LiveChatConversationPane
				thread={selectedThread}
				{messages}
				loading={loadingMessages}
				sending={sendingReply}
				onSendReply={sendReply}
				onToggleAI={toggleThreadAI}
				onToggleStatus={toggleThreadStatus}
			/>
		</div>
	</div>
</div>
