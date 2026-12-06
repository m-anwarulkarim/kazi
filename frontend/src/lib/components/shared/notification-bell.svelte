<script lang="ts">
	import { goto } from '$app/navigation';
	import { notifications } from '$lib/stores/notification.svelte';
	import {
		requestDesktopNotificationPermission,
		showDesktopNotification
	} from '$lib/utils/desktop-notification';
	import { toast } from 'svelte-sonner';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Bell, Package, Truck, Tag, Info, Sparkles, CheckCheck, UtensilsCrossed } from 'lucide-svelte';
	import type { Notification } from '$lib/types';

	interface Props {
		/** Icon button size. "compact" (8x8) for mobile headers, "default" (9x9) for desktop. */
		size?: 'compact' | 'default';
		/** Icon/button color classes — override per panel's topbar theme. */
		buttonClass?: string;
	}

	let {
		size = 'default',
		buttonClass = 'text-slate-500 hover:text-slate-800 hover:bg-slate-100'
	}: Props = $props();

	let open = $state(false);
	let dim = $derived(size === 'compact' ? 'w-8 h-8' : 'w-9 h-9');

	function getIcon(type: string) {
		switch (type?.toLowerCase()) {
			case 'smart_craving':
				return Sparkles;
			case 'order':
				return Package;
			case 'delivery':
				return Truck;
			case 'promo':
				return Tag;
			default:
				return Info;
		}
	}

	function formatTime(iso: string): string {
		const diff = Date.now() - new Date(iso).getTime();
		const mins = Math.floor(diff / 60000);
		if (mins < 1) return t('admin_courier_just_now');
		if (mins < 60) return i18n.isBangla ? `${mins} মিনিট আগে` : `${mins}m ago`;
		const hrs = Math.floor(mins / 60);
		if (hrs < 24) return i18n.isBangla ? `${hrs} ঘন্টা আগে` : `${hrs}h ago`;
		const days = Math.floor(hrs / 24);
		return i18n.isBangla ? `${days} দিন আগে` : `${days}d ago`;
	}

	function getLinkUrl(notif: Notification): string {
		const raw = notif?.data as Record<string, unknown> | undefined;
		if (!raw) return '';
		if (typeof raw.link_url === 'string' && raw.link_url) return raw.link_url;
		if (typeof raw.click_url === 'string' && raw.click_url) return raw.click_url;
		return '';
	}

	function getImageUrl(notif: Notification): string {
		const raw = notif?.data as Record<string, unknown> | undefined;
		if (!raw) return '';
		if (typeof raw.image_url === 'string' && raw.image_url) return raw.image_url;
		if (typeof raw.image === 'string' && raw.image) return raw.image;
		if (typeof raw.photo_url === 'string' && raw.photo_url) return raw.photo_url;
		return '';
	}

	async function sendTestFoodNotification() {
		const perm = await requestDesktopNotificationPermission();
		if (perm !== 'granted') {
			toast.error(
				i18n.isBangla
					? 'ব্রাউজার নোটিফিকেশন পারমিশন Allow করুন'
					: 'Please allow browser notification permission first'
			);
			return;
		}
		const ok = await showDesktopNotification(
			i18n.isBangla ? 'গরম গরম সিজলিং চাওমিন রেডি!' : 'Hot Sizzling Chow Mein — Order Now!',
			{
				body: i18n.isBangla
					? 'Haq Plus থেকে স্পেশাল অফার! ক্লিক করে এখনই দেখুন →'
					: 'Fresh from Haq Plus — tap to explore Chinese & Noodles →',
				image: 'https://images.unsplash.com/photo-1617093727343-374698b1b08d?w=800&auto=format&fit=crop&q=80',
				linkUrl: '/category/chinese',
				tag: `kazi-food-test-${Date.now()}`
			}
		);
		if (ok) {
			toast.success(i18n.isBangla ? 'খাবারের ইমেজসহ নোটিফিকেশন পাঠানো হয়েছে!' : 'Rich food notification sent!');
		}
	}

	function toggleOpen() {
		open = !open;
		// Opening the bell clears the unread badge, same as visiting the notifications page.
		if (open && notifications.unreadCount > 0) {
			notifications.markAllRead();
		}
	}

	function handleItemClick(notif: Notification) {
		open = false;
		const linkUrl = getLinkUrl(notif);
		if (linkUrl) goto(linkUrl);
	}
</script>

<div class="relative shrink-0">
	<button
		type="button"
		onclick={toggleOpen}
		class="{dim} relative rounded-xl flex items-center justify-center transition-colors cursor-pointer {buttonClass}"
		title={t('admin_notifications')}
		aria-label={t('admin_notifications')}
	>
		<Bell class="w-4 h-4" />
		{#if notifications.unreadCount > 0}
			<span
				class="absolute -top-1 -right-1 min-w-[16px] h-[16px] px-1 rounded-full bg-rose-500 text-white text-[9px] font-black flex items-center justify-center ring-2 ring-white"
			>
				{notifications.unreadCount > 9 ? '9+' : notifications.unreadCount}
			</span>
		{/if}
	</button>

	{#if open}
		<button
			type="button"
			class="fixed inset-0 z-40 cursor-default"
			aria-label="Close notifications"
			onclick={() => (open = false)}
		></button>
		<div
			class="absolute right-0 top-full mt-2 w-80 max-h-[26rem] overflow-y-auto rounded-2xl border border-slate-200 bg-white shadow-2xl z-50"
		>
			<div class="flex items-center justify-between px-4 py-3 border-b border-slate-100 sticky top-0 bg-white gap-2">
				<span class="text-sm font-bold text-slate-900">{t('notifications')}</span>
				<button
					type="button"
					onclick={sendTestFoodNotification}
					class="text-[11px] font-bold text-emerald-700 bg-emerald-50 hover:bg-emerald-100 border border-emerald-200 px-2 py-1 rounded-lg transition-colors cursor-pointer inline-flex items-center gap-1"
				>
					<UtensilsCrossed class="w-3 h-3" />
					<span>{i18n.isBangla ? 'টেস্ট নোটিফিকেশন' : 'Test Alert'}</span>
				</button>
			</div>

			{#if notifications.loading}
				<div class="p-6 text-center text-xs text-slate-400">{t('loading')}</div>
			{:else if notifications.items.length === 0}
				<div class="p-6 text-center text-xs text-slate-400">{t('no_notifications_yet')}</div>
			{:else}
				{#each notifications.items.slice(0, 8) as notif (notif.id)}
					{@const Icon = getIcon(notif.type)}
					{@const imgUrl = getImageUrl(notif)}
					<button
						type="button"
						onclick={() => handleItemClick(notif)}
						class="w-full flex items-start gap-3 px-4 py-3 text-left border-b border-slate-50 last:border-0 hover:bg-slate-50 transition-colors cursor-pointer {notif.is_read
							? ''
							: 'bg-emerald-50/40'}"
					>
						{#if imgUrl}
							<img
								src={imgUrl}
								alt={notif.title}
								class="w-11 h-11 rounded-xl object-cover shrink-0 mt-0.5 border border-slate-200"
							/>
						{:else}
							<div class="w-8 h-8 rounded-lg bg-slate-100 text-slate-500 flex items-center justify-center shrink-0 mt-0.5">
								<Icon class="w-4 h-4" />
							</div>
						{/if}
						<div class="min-w-0 flex-1">
							<p class="text-xs font-bold text-slate-900 truncate">{notif.title}</p>
							<p class="text-[11px] text-slate-500 line-clamp-2 mt-0.5">{notif.message}</p>
							<p class="text-[10px] text-slate-400 mt-1">{formatTime(notif.created_at)}</p>
						</div>
					</button>
				{/each}
			{/if}

			<a
				href="/notifications"
				onclick={() => (open = false)}
				class="block text-center text-xs font-bold text-emerald-600 py-2.5 border-t border-slate-100 hover:bg-slate-50 sticky bottom-0 bg-white"
			>
				{t('view_all_notifications')}
			</a>
		</div>
	{/if}
</div>
