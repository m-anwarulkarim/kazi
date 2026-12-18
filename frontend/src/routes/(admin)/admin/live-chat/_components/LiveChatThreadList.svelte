<script lang="ts">
	import { Input } from '$lib/components/ui/input/index.js';
	import { Search, Bot, UserCheck, Store, Bike, User, MessageSquare, Loader2 } from 'lucide-svelte';

	export interface LiveChatThread {
		id: string;
		user_id?: string | null;
		session_key?: string;
		portal: 'customer' | 'merchant' | 'rider' | string;
		title: string;
		user_name: string;
		user_phone?: string;
		merchant_id?: string | null;
		merchant_name?: string;
		driver_id?: string | null;
		country_code?: string;
		ai_enabled: boolean;
		handled_by: 'ai' | 'human_admin' | string;
		assigned_admin_name?: string;
		unread_admin_count: number;
		message_count: number;
		last_message_preview: string;
		last_sender_type?: string;
		status: string;
		last_message_at: string;
	}

	let {
		threads = [],
		selectedId = '',
		loading = false,
		portalFilter = 'all',
		statusFilter = 'open',
		searchQuery = $bindable(''),
		summary = { customer: { open: 0, unread: 0 }, merchant: { open: 0, unread: 0 }, rider: { open: 0, unread: 0 } },
		onPortalChange,
		onStatusChange,
		onSelect
	}: {
		threads: LiveChatThread[];
		selectedId: string;
		loading?: boolean;
		portalFilter: string;
		statusFilter: string;
		searchQuery: string;
		summary: Record<string, { open: number; unread: number }>;
		onPortalChange: (portal: string) => void;
		onStatusChange: (status: string) => void;
		onSelect: (thread: LiveChatThread) => void;
	} = $props();

	const totalUnread = $derived(
		(summary.customer?.unread || 0) + (summary.merchant?.unread || 0) + (summary.rider?.unread || 0)
	);

	const portalTabs = $derived([
		{ id: 'all', label: 'All', unread: totalUnread },
		{ id: 'customer', label: 'Customers', unread: summary.customer?.unread || 0 },
		{ id: 'merchant', label: 'Merchants', unread: summary.merchant?.unread || 0 },
		{ id: 'rider', label: 'Riders', unread: summary.rider?.unread || 0 }
	]);

	function relTime(iso: string): string {
		if (!iso) return '';
		const diff = Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 1000));
		if (diff < 60) return 'now';
		if (diff < 3600) return `${Math.floor(diff / 60)}m`;
		if (diff < 86400) return `${Math.floor(diff / 3600)}h`;
		return `${Math.floor(diff / 86400)}d`;
	}

	function roleBadge(t: LiveChatThread): { label: string; cls: string } {
		if (t.portal === 'merchant') {
			return {
				label: t.merchant_name ? `Merchant · ${t.merchant_name}` : 'Merchant',
				cls: 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800'
			};
		}
		if (t.portal === 'rider') {
			return {
				label: 'Rider',
				cls: 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800'
			};
		}
		return {
			label: t.user_id ? 'Customer' : 'Guest',
			cls: 'bg-sky-50 text-sky-700 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800'
		};
	}
</script>

<div class="flex flex-col h-full rounded-2xl border border-slate-200/80 dark:border-slate-800 bg-white dark:bg-slate-900 overflow-hidden shadow-2xs">
	<div class="p-3 border-b border-slate-200/80 dark:border-slate-800 space-y-2.5">
		<!-- Portal Tabs -->
		<div class="grid grid-cols-4 gap-1 rounded-xl bg-slate-100 dark:bg-slate-950 p-1">
			{#each portalTabs as tab (tab.id)}
				<button
					type="button"
					onclick={() => onPortalChange(tab.id)}
					class="relative flex items-center justify-center gap-1 rounded-lg px-2 py-1.5 text-[11px] font-bold transition-all cursor-pointer {portalFilter === tab.id
						? 'bg-[#5845eb] text-white shadow-xs'
						: 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-white'}"
				>
					<span class="truncate">{tab.label}</span>
					{#if tab.unread > 0}
						<span class="inline-flex h-4 min-w-4 items-center justify-center rounded-full px-1 text-[9px] font-black {portalFilter === tab.id ? 'bg-white text-[#5845eb]' : 'bg-rose-500 text-white'}">
							{tab.unread > 99 ? '99+' : tab.unread}
						</span>
					{/if}
				</button>
			{/each}
		</div>

		<!-- Search & Status pills -->
		<div class="flex items-center gap-1.5">
			<div class="relative flex-1">
				<Search class="absolute left-2.5 top-1/2 -translate-y-1/2 h-3.5 w-3.5 text-slate-400" />
				<Input
					type="text"
					bind:value={searchQuery}
					placeholder="Search name, store, phone..."
					class="h-8 pl-8 text-xs bg-slate-50 dark:bg-slate-950"
				/>
			</div>
			<div class="flex items-center rounded-lg border border-slate-200 dark:border-slate-800 p-0.5 text-[10px] font-bold">
				{#each (['open', 'resolved', 'all'] as const) as st (st)}
					<button
						type="button"
						onclick={() => onStatusChange(st)}
						class="rounded-md px-2 py-1 capitalize cursor-pointer {statusFilter === st
							? 'bg-slate-900 text-white dark:bg-white dark:text-slate-900'
							: 'text-slate-500 hover:text-slate-900 dark:hover:text-white'}"
					>
						{st}
					</button>
				{/each}
			</div>
		</div>
	</div>

	<div class="flex-1 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800/80">
		{#if loading && threads.length === 0}
			<div class="flex items-center justify-center gap-2 py-16 text-xs text-slate-400">
				<Loader2 class="h-4 w-4 animate-spin" /> Loading live threads...
			</div>
		{:else if threads.length === 0}
			<div class="flex flex-col items-center justify-center py-16 px-4 text-center space-y-1.5">
				<MessageSquare class="h-8 w-8 text-slate-300 dark:text-slate-700" />
				<p class="text-xs font-bold text-slate-600 dark:text-slate-300">No conversations in this view</p>
				<p class="text-[11px] text-slate-400">Incoming Customer, Merchant &amp; Rider Kazi AI chats appear here live.</p>
			</div>
		{:else}
			{#each threads as t (t.id)}
				{@const rb = roleBadge(t)}
				{@const isSelected = t.id === selectedId}
				{@const isHuman = !t.ai_enabled || t.handled_by === 'human_admin'}
				<button
					type="button"
					onclick={() => onSelect(t)}
					class="w-full text-left p-3 transition-colors cursor-pointer {isSelected
						? 'bg-indigo-50/80 dark:bg-indigo-950/40 border-l-2 border-l-[#5845eb]'
						: 'hover:bg-slate-50 dark:hover:bg-slate-800/40'}"
				>
					<div class="flex items-start justify-between gap-2">
						<div class="flex items-center gap-2 min-w-0">
							<span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300">
								{#if t.portal === 'merchant'}
									<Store class="h-4 w-4 text-emerald-600" />
								{:else if t.portal === 'rider'}
									<Bike class="h-4 w-4 text-amber-600" />
								{:else}
									<User class="h-4 w-4 text-sky-600" />
								{/if}
							</span>
							<div class="min-w-0">
								<p class="text-xs font-black text-slate-900 dark:text-white truncate">
									{t.user_name || 'Guest'}
								</p>
								<span class="inline-flex items-center rounded-md border px-1.5 py-0.5 text-[9px] font-bold {rb.cls} max-w-[160px] truncate">
									{rb.label}
								</span>
							</div>
						</div>
						<div class="flex flex-col items-end gap-1 shrink-0">
							<span class="text-[10px] font-semibold text-slate-400">{relTime(t.last_message_at)}</span>
							{#if t.unread_admin_count > 0}
								<span class="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-rose-500 px-1 text-[9px] font-black text-white">
									{t.unread_admin_count}
								</span>
							{/if}
						</div>
					</div>

					<p class="mt-2 text-[11px] text-slate-600 dark:text-slate-300 line-clamp-2">
						{#if t.last_sender_type === 'ai'}
							<span class="font-bold text-indigo-600 dark:text-indigo-400">AI:</span>
						{:else if t.last_sender_type === 'admin'}
							<span class="font-bold text-emerald-600 dark:text-emerald-400">Admin:</span>
						{/if}
						{t.last_message_preview || t.title || 'New conversation'}
					</p>

					<div class="mt-2 flex items-center justify-between gap-2">
						{#if isHuman}
							<span class="inline-flex items-center gap-1 rounded-full bg-emerald-100 dark:bg-emerald-950/70 px-2 py-0.5 text-[10px] font-bold text-emerald-700 dark:text-emerald-300">
								<UserCheck class="h-3 w-3" /> Human Takeover
							</span>
						{:else}
							<span class="inline-flex items-center gap-1 rounded-full bg-indigo-100 dark:bg-indigo-950/70 px-2 py-0.5 text-[10px] font-bold text-indigo-700 dark:text-indigo-300">
								<Bot class="h-3 w-3" /> AI Active
							</span>
						{/if}
						<span class="text-[10px] text-slate-400">{t.message_count} msgs</span>
					</div>
				</button>
			{/each}
		{/if}
	</div>
</div>
