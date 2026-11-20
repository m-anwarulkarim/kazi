<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { notifications } from '$lib/stores/notification.svelte';
	import { auth } from '$lib/stores/auth.svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { initPushNotifications } from '$lib/utils/push-notifications';
	import { Button } from '$lib/components/ui/button/index.js';
	import type { Notification } from '$lib/types';
	import {
		Bell,
		BellRing,
		ArrowLeft,
		ArrowUpRight,
		CheckCheck,
		Loader2,
		LogIn,
		Package,
		Truck,
		Tag,
		Info,
		BellOff,
		Sparkles,
		Send
	} from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);

	function getIcon(type: string) {
		switch (type?.toLowerCase()) {
			case 'smart_craving': return Sparkles;
			case 'order': return Package;
			case 'delivery': return Truck;
			case 'promo': return Tag;
			default: return Info;
		}
	}

	function getLinkUrl(notif: Notification): string {
		const raw = notif?.data as unknown;
		if (!raw) return '';
		if (typeof raw === 'string') {
			try {
				const parsed = JSON.parse(raw);
				return typeof parsed?.link_url === 'string' ? parsed.link_url : '';
			} catch {
				return '';
			}
		}
		if (typeof raw === 'object') {
			const url = (raw as Record<string, unknown>).link_url;
			return typeof url === 'string' ? url : '';
		}
		return '';
	}

	async function handleNotificationClick(notif: Notification) {
		if (!notif.is_read) {
			notifications.markRead(notif.id);
		}
		const linkUrl = getLinkUrl(notif);
		if (linkUrl) {
			await goto(linkUrl);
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

	let isTestingPush = $state(false);
	let pushPerm = $state(typeof window !== 'undefined' && 'Notification' in window ? Notification.permission : 'default');

	async function handleEnablePush() {
		const res = await initPushNotifications();
		if (typeof window !== 'undefined' && 'Notification' in window) {
			pushPerm = Notification.permission;
		}
		if (res.ok) {
			toast.success(isBn ? '🎉 পুশ নোটিফিকেশন সফলভাবে চালু হয়েছে!' : '🎉 Push notifications enabled!');
			if ('Notification' in window && Notification.permission === 'granted') {
				try {
					new Notification('🎉 KAZI SuperApp', {
						body: isBn ? 'ডিভাইস নোটিফিকেশন সফলভাবে চালু হয়েছে!' : 'Device push notifications are now active!',
						icon: '/favicon.svg'
					});
				} catch (e) {
					console.warn('Native notification failed', e);
				}
			}
		} else if (res.permission === 'denied') {
			toast.error(
				isBn
					? '⚠️ ব্রাউজারে নোটিফিকেশন ব্লক করা আছে! অ্যাড্রেস বারের বামের সাইট আইকন (🔒 বা 🎛️) থেকে Notifications Allow করুন।'
					: '⚠️ Notifications blocked! Click the lock/settings icon in address bar to Allow.'
			);
		} else {
			toast.info(
				isBn
					? `অনুমতি দেওয়া হয়নি (${res.error || 'Pending'})`
					: `Permission not granted (${res.error || 'Pending'})`
			);
		}
	}

	async function handleSendTestPush() {
		try {
			isTestingPush = true;
			const res = await initPushNotifications();
			if (typeof window !== 'undefined' && 'Notification' in window) {
				pushPerm = Notification.permission;
			}
			await api.post('/notifications/test', {});
			if (res.ok) {
				toast.success(
					isBn
						? '🎉 টেস্ট পুশ পাঠানো হয়েছে (ডিভাইসের নোটিফিকেশন চেক করুন)!'
						: '🎉 Test push sent (check your device notification)!'
				);
				if ('Notification' in window && Notification.permission === 'granted') {
					try {
						new Notification('🎉 KAZI Test Push Notification', {
							body: 'Firebase Cloud Messaging (FCM v1) is working perfectly!',
							icon: '/favicon.svg'
						});
					} catch (e) {
						console.warn('Native notification failed', e);
					}
				}
			} else if (res.permission === 'denied') {
				toast.error(
					isBn
						? '⚠️ ব্রাউজারে নোটিফিকেশন ব্লক করা আছে! অ্যাড্রেস বারের বামের সাইট আইকন (🔒 বা 🎛️) থেকে Notifications: Allow করুন।'
						: '⚠️ Notifications are blocked in browser! Click the lock/settings icon next to address bar and Allow notifications.'
				);
			} else if (res.permission === 'default') {
				toast.info(
					isBn
						? '⚠️ ব্রাউজার নোটিফিকেশন পারমিশন বক্সে "Allow" দিন।'
						: '⚠️ Please click "Allow" on the browser notification prompt.'
				);
			} else {
				toast.error(
					isBn
						? `নোটিফিকেশন সমস্যা: ${res.error || 'অজানা ত্রুটি'}`
						: `Push notification error: ${res.error || 'Unknown error'}`
				);
			}
			await notifications.fetch();
		} catch (e: any) {
			toast.error(e?.message || (isBn ? 'নোটিফিকেশন পাঠাতে সমস্যা হয়েছে' : 'Failed to send test push'));
		} finally {
			isTestingPush = false;
		}
	}

	onMount(() => {
		if (auth.user) {
			notifications.fetch();
			if (typeof window !== 'undefined' && 'Notification' in window) {
				pushPerm = Notification.permission;
			}
		}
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
			<div class="flex items-center gap-2">
				{#if auth.user}
					<Button
						onclick={handleSendTestPush}
						disabled={isTestingPush}
						variant="outline"
						size="sm"
						class="rounded-xl border-[#00EB79]/40 bg-emerald-500/10 text-emerald-700 dark:text-[#00EB79] text-xs font-bold gap-1.5 hover:bg-emerald-500/20"
					>
						{#if isTestingPush}
							<Loader2 class="w-3.5 h-3.5 animate-spin" />
						{:else}
							<Send class="w-3.5 h-3.5" />
						{/if}
						{isBn ? 'টেস্ট পুশ' : 'Test Push'}
					</Button>
				{/if}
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
		</div>

		{#if auth.user && pushPerm === 'denied'}
			<div class="rounded-2xl border border-amber-500/30 bg-amber-500/10 p-4 flex items-center justify-between gap-3">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-amber-500/20 flex items-center justify-center shrink-0">
						<BellOff class="w-5 h-5 text-amber-500" />
					</div>
					<div>
						<h4 class="text-sm font-bold text-amber-800 dark:text-amber-300">
							{isBn ? 'ব্রাউজারে নোটিফিকেশন ব্লক করা আছে' : 'Notifications Blocked in Browser'}
						</h4>
						<p class="text-xs text-amber-700/80 dark:text-amber-400/80">
							{isBn ? 'ডিভাইসের স্ক্রিনে নোটিফিকেশন পেতে অ্যাড্রেস বারের বামের আইকন (🔒 বা 🎛️) থেকে Notifications Allow করুন।' : 'Click the site info/lock icon in your address bar and set Notifications to Allow.'}
						</p>
					</div>
				</div>
				<Button
					onclick={() => { if (typeof window !== 'undefined' && 'Notification' in window) pushPerm = Notification.permission; }}
					size="sm"
					variant="outline"
					class="border-amber-500/40 text-amber-700 dark:text-amber-300 hover:bg-amber-500/15 text-xs font-bold rounded-xl shrink-0"
				>
					{isBn ? 'যাচাই করুন' : 'Re-check'}
				</Button>
			</div>
		{:else if auth.user && pushPerm !== 'granted'}
			<div class="rounded-2xl border border-emerald-500/20 bg-emerald-500/5 p-4 flex items-center justify-between gap-3">
				<div class="flex items-center gap-3">
					<div class="w-10 h-10 rounded-xl bg-[#00EB79]/15 flex items-center justify-center shrink-0">
						<BellRing class="w-5 h-5 text-[#00EB79]" />
					</div>
					<div>
						<h4 class="text-sm font-bold text-slate-800 dark:text-slate-200">
							{isBn ? 'ব্রাউজার পুশ নোটিফিকেশন চালু করুন' : 'Enable Browser Push Notifications'}
						</h4>
						<p class="text-xs text-slate-500 dark:text-slate-400">
							{isBn ? 'অর্ডার আপডেট ও অফার সাথে সাথে স্ক্রিনে পেতে নোটিফিকেশন এলাউ করুন' : 'Get instant real-time alerts for orders and exclusive promos'}
						</p>
					</div>
				</div>
				<Button
					onclick={handleEnablePush}
					size="sm"
					class="bg-[#00EB79] hover:bg-[#00D16B] text-[#04110D] font-bold rounded-xl text-xs shrink-0"
				>
					{isBn ? 'অনুমতি দিন' : 'Enable'}
				</Button>
			</div>
		{/if}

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
					{@const linkUrl = getLinkUrl(notif)}
					<button
						onclick={() => handleNotificationClick(notif)}
						class="w-full text-left bg-white dark:bg-slate-900 rounded-2xl border p-4 flex items-start gap-3 transition-all cursor-pointer hover:border-emerald-300 dark:hover:border-emerald-800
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
							<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5 line-clamp-2">
								{notif.message || (notif as any).body || ''}
							</p>
							<div class="flex items-center justify-between gap-2 mt-2">
								<p class="text-[11px] text-slate-400 dark:text-slate-500">{formatTime(notif.created_at)}</p>
								{#if linkUrl}
									<span class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-emerald-50 dark:bg-emerald-950/60 text-emerald-700 dark:text-[#00EB79] border border-emerald-200 dark:border-emerald-800/70 text-[11px] font-bold">
										<span>{isBn ? 'খাবার দেখুন →' : 'Explore →'}</span>
										<ArrowUpRight class="w-3 h-3" />
									</span>
								{/if}
							</div>
						</div>
					</button>
				{/each}
			</div>
		{/if}
	</div>
</div>
