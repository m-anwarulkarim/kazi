<script lang="ts">
	import { onMount } from 'svelte';
	import { notifications } from '$lib/stores/notification.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import {
		Bell,
		ArrowLeft,
		CheckCheck,
		Loader2,
		LogIn,
		Package,
		Truck,
		Tag,
		Info,
		BellOff
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	function getIcon(type: string) {
		switch (type) {
			case 'order': return Package;
			case 'delivery': return Truck;
			case 'promo': return Tag;
			default: return Info;
		}
	}

	function formatTime(iso: string): string {
		const d = new Date(iso);
		const now = new Date();
		const diff = now.getTime() - d.getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return isBn ? 'এইমাত্র' : 'Just now';
		if (mins < 60) return isBn ? `${mins} মিনিট আগে` : `${mins}m ago`;
		const hrs = Math.floor(mins / 60);
		if (hrs < 24) return isBn ? `${hrs} ঘন্টা আগে` : `${hrs}h ago`;
		const days = Math.floor(hrs / 24);
		if (days < 7) return isBn ? `${days} দিন আগে` : `${days}d ago`;
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', { month: 'short', day: 'numeric' });
	}

	onMount(() => {
		if (auth.user) notifications.fetch();
	});
</script>

<svelte:head>
	<title>{isBn ? 'নোটিফিকেশন | KAZI SuperApp' : 'Notifications | KAZI SuperApp'}</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 dark:bg-[#04110D] py-6 px-4 sm:px-6 lg:px-8">
	<div class="max-w-2xl mx-auto space-y-5">
		<div class="flex items-center justify-between">
			<div class="flex items-center gap-3">
				<a href="/">
					<Button variant="outline" size="icon" class="rounded-xl border-slate-200 dark:border-slate-700 h-10 w-10">
						<ArrowLeft class="w-4 h-4" />
					</Button>
				</a>
				<div>
					<h1 class="text-xl font-black text-slate-900 dark:text-white tracking-tight flex items-center gap-2">
						<Bell class="w-5 h-5 text-[#00EB79]" />
						{isBn ? 'নোটিফিকেশন' : 'Notifications'}
					</h1>
					{#if notifications.unreadCount > 0}
						<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
							{isBn ? `${notifications.unreadCount}টি অপঠিত` : `${notifications.unreadCount} unread`}
						</p>
					{/if}
				</div>
			</div>
			{#if notifications.items.length > 0 && notifications.unreadCount > 0}
				<Button
					onclick={() => notifications.markAllRead()}
					variant="outline"
					size="sm"
					class="rounded-xl border-slate-200 dark:border-slate-700 text-xs font-bold gap-1"
				>
					<CheckCheck class="w-3.5 h-3.5" />
					{isBn ? 'সব পড়া হয়েছে' : 'Mark all read'}
				</Button>
			{/if}
		</div>

		{#if !auth.user}
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-4">
				<LogIn class="w-12 h-12 text-slate-300 dark:text-slate-600 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300">
					{isBn ? 'নোটিফিকেশন দেখতে লগইন করুন' : 'Sign in to view notifications'}
				</h3>
				<a href="/auth/login">
					<Button class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] rounded-xl px-6 text-sm font-bold mt-2">
						{isBn ? 'লগইন করুন' : 'Sign In'}
					</Button>
				</a>
			</div>
		{:else if notifications.loading}
			<div class="py-20 text-center">
				<Loader2 class="w-8 h-8 text-[#00EB79] animate-spin mx-auto" />
				<p class="text-sm text-slate-500 mt-3">{isBn ? 'লোড হচ্ছে...' : 'Loading...'}</p>
			</div>
		{:else if notifications.items.length === 0}
			<div class="bg-white dark:bg-slate-900 rounded-3xl border border-slate-200 dark:border-slate-800 p-12 text-center space-y-4">
				<BellOff class="w-14 h-14 text-slate-200 dark:text-slate-700 mx-auto" />
				<h3 class="font-bold text-slate-700 dark:text-slate-300 text-lg">
					{isBn ? 'কোনো নোটিফিকেশন নেই' : 'No notifications yet'}
				</h3>
				<p class="text-xs text-slate-400 max-w-sm mx-auto">
					{isBn ? 'অর্ডার আপডেট, অফার ও প্রোমো সব এখানে আসবে' : 'Order updates, exclusive offers, and alerts will appear here'}
				</p>
			</div>
		{:else}
			<div class="space-y-2">
				{#each notifications.items as notif}
					{@const Icon = getIcon(notif.type)}
					<button
						onclick={() => { if (!notif.is_read) notifications.markRead(notif.id); }}
						class="w-full text-left bg-white dark:bg-slate-900 rounded-2xl border p-4 flex items-start gap-3 transition-all cursor-pointer
							{notif.is_read
								? 'border-slate-200 dark:border-slate-800'
								: 'border-[#00EB79]/30 bg-emerald-50/40 dark:bg-emerald-950/20 shadow-xs'}"
					>
						<div class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0
							{notif.is_read
								? 'bg-slate-100 dark:bg-slate-800 text-slate-400'
								: 'bg-[#00EB79]/15 text-[#00EB79]'}">
							<Icon class="w-4 h-4" />
						</div>
						<div class="flex-1 min-w-0">
							<div class="flex items-start justify-between gap-2">
								<h4 class="text-sm font-bold text-slate-900 dark:text-white {!notif.is_read ? 'text-emerald-700 dark:text-[#00EB79]' : ''}">
									{notif.title}
								</h4>
								{#if !notif.is_read}
									<span class="w-2 h-2 rounded-full bg-[#00EB79] shrink-0 mt-1.5"></span>
								{/if}
							</div>
							<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-2">{notif.message}</p>
							<p class="text-[11px] text-slate-400 dark:text-slate-500 mt-1">{formatTime(notif.created_at)}</p>
						</div>
					</button>
				{/each}
			</div>
		{/if}
	</div>
</div>
