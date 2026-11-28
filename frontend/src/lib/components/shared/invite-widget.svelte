<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { api } from '$lib/api';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Share2, Copy, Loader2, Gift, Sparkles } from 'lucide-svelte';
	import ProfessionalShareModal from './ProfessionalShareModal.svelte';

	let isBn = $derived(i18n.isBangla);

	interface Props {
		role: 'customer' | 'rider' | 'merchant';
		compact?: boolean;
	}
	let { role, compact = false }: Props = $props();

	interface ReferralRow {
		id: string;
		code: string;
		status: string;
		reward_points: number;
		created_at: string;
	}
	interface ReferralStats {
		total_referrals: number;
		completed_referrals: number;
		total_points_earned: number;
	}

	let code = $state('');
	let loading = $state(true);
	let stats = $state<ReferralStats | null>(null);
	let showShareModal = $state(false);

	// Informational copy only — the real amounts live in referral_reward_rules, admin-editable via
	// /admin/referrals. Hardcoded here (matching the 3 seeded defaults) rather than fetched, since
	// a stale number after an admin edits a rule is a minor, self-correcting-on-next-load cosmetic
	// issue, not worth an extra authenticated round trip on every widget mount across every panel.
	const REWARD_COPY: Record<Props['role'], { bn: string; en: string }> = {
		customer: {
			bn: 'বন্ধু জয়েন করে প্রথম অর্ডার সম্পন্ন করলে আপনি ৫০ পয়েন্ট পাবেন',
			en: 'Get 50 points once your friend completes their first order'
		},
		rider: {
			bn: 'বন্ধু রাইডার হিসেবে জয়েন করলে আপনি ৳৩০০ বোনাস পাবেন',
			en: 'Get ৳300 bonus once your friend joins as a rider'
		},
		merchant: {
			bn: 'বন্ধুর দোকান জয়েন করলে আপনি বোনাস পাবেন (অ্যাডমিন থেকে পরিশোধিত)',
			en: "Get a bonus once your friend's shop joins (paid out by admin)"
		}
	};

	const SHARE_TEXT: Record<Props['role'], { bn: string; en: string }> = {
		customer: {
			bn: 'আমার সাথে KAZI-তে জয়েন করো, খাবার-পার্সেল-রাইড সব একই অ্যাপে!',
			en: 'Join me on KAZI — food, parcels, rides, all in one app!'
		},
		rider: {
			bn: 'KAZI-তে রাইডার হিসেবে জয়েন করো, আমার রেফারেল লিংক দিয়ে!',
			en: 'Join KAZI as a rider with my invite link!'
		},
		merchant: {
			bn: 'তোমার দোকান KAZI-তে অনলাইনে নিয়ে এসো — আমার রেফারেল লিংক দিয়ে জয়েন করো!',
			en: "Bring your shop online on KAZI — join with my invite link!"
		}
	};

	let inviteUrl = $derived(
		code && typeof window !== 'undefined' ? `${window.location.origin}/?ref=${code}` : ''
	);

	async function loadOrGenerate() {
		loading = true;
		try {
			const myRes = await api
				.get<{ referrals: ReferralRow[]; total: number }>('/referrals/my')
				.catch(() => null);
			const existing = myRes?.data?.referrals?.[0]?.code;
			if (existing) {
				code = existing;
			} else {
				const genRes = await api.post<ReferralRow>('/referrals/generate', {});
				if (genRes.success && genRes.data) code = genRes.data.code;
			}
			const statsRes = await api.get<ReferralStats>('/referrals/stats').catch(() => null);
			if (statsRes?.success && statsRes.data) stats = statsRes.data;
		} catch {
			toast.error(isBn ? 'ইনভাইট কোড লোড করা যায়নি' : 'Failed to load invite code');
		} finally {
			loading = false;
		}
	}

	async function copyLink() {
		try {
			await navigator.clipboard.writeText(inviteUrl);
			toast.success(isBn ? 'লিংক কপি হয়েছে!' : 'Link copied!');
		} catch {
			toast.error(isBn ? 'কপি করা যায়নি' : 'Could not copy');
		}
	}

	function share() {
		if (!code) return;
		showShareModal = true;
	}

	onMount(() => {
		loadOrGenerate();
	});
</script>

<Card
	class="rounded-2xl border-0 shadow-lg bg-gradient-to-br from-indigo-500 to-purple-600 text-white overflow-hidden relative"
>
	<div class="absolute top-0 right-0 w-32 h-32 bg-white/10 rounded-full -translate-y-8 translate-x-8"></div>
	<CardContent class="relative {compact ? 'p-4 space-y-2.5' : 'p-5 space-y-3'}">
		<div class="flex items-center gap-2">
			<Gift class="w-5 h-5" />
			<span class="text-sm font-bold">{isBn ? 'বন্ধুকে ইনভাইট করুন ও বোনাস পান' : 'Invite & Earn'}</span>
		</div>
		{#if loading}
			<Loader2 class="w-5 h-5 animate-spin" />
		{:else if code}
			<div class="flex items-center gap-2 flex-wrap">
				<span class="text-xl font-black tracking-widest">{code}</span>
				<Button size="sm" onclick={share} class="bg-white/20 hover:bg-white/30 text-white rounded-xl h-8 text-xs">
					<Share2 class="w-3.5 h-3.5 mr-1" />
					{isBn ? 'শেয়ার' : 'Share'}
				</Button>
				<Button
					size="sm"
					variant="ghost"
					onclick={copyLink}
					class="hover:bg-white/20 text-white rounded-xl h-8 text-xs"
				>
					<Copy class="w-3.5 h-3.5 mr-1" />
					{isBn ? 'কপি' : 'Copy'}
				</Button>
			</div>
			<p class="text-xs opacity-90">{isBn ? REWARD_COPY[role].bn : REWARD_COPY[role].en}</p>
			{#if stats && !compact}
				<div class="flex items-center gap-4 text-xs pt-1 opacity-90">
					<span>{isBn ? `মোট ইনভাইট: ${stats.total_referrals}` : `Total invites: ${stats.total_referrals}`}</span>
					<span class="flex items-center gap-1">
						<Sparkles class="w-3 h-3" />
						{isBn ? `সম্পন্ন: ${stats.completed_referrals}` : `Completed: ${stats.completed_referrals}`}
					</span>
				</div>
			{/if}
		{:else}
			<p class="text-xs opacity-75">{isBn ? 'কোড লোড করা যায়নি' : 'Could not load invite code'}</p>
		{/if}
	</CardContent>
</Card>

{#if showShareModal}
	<ProfessionalShareModal
		open={showShareModal}
		url={inviteUrl}
		referralCode={code}
		title="KAZI SuperApp"
		text={isBn ? SHARE_TEXT[role].bn : SHARE_TEXT[role].en}
		{isBn}
		onclose={() => (showShareModal = false)}
	/>
{/if}
