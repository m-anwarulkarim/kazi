<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { i18n, formatNumber } from '$lib/i18n/index.svelte.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import {
		Crown,
		Trophy,
		Plus,
		Pencil,
		Trash2,
		RefreshCw,
		Sparkles,
		Users,
		History,
		Search,
		CheckCircle2,
		Calendar,
		ToggleLeft,
		ToggleRight,
		SlidersHorizontal,
		ArrowUpRight,
		ArrowDownRight,
		Loader2,
		ChevronLeft,
		ChevronRight,
		AlertTriangle,
		Gift,
		Clock,
		Layers
	} from 'lucide-svelte';

	interface LoyaltyStats {
		total_members: number;
		active_members: number;
		family_pooled_members: number;
		available_points_sum: number;
		lifetime_points_sum: number;
		total_tiers: number;
		total_challenges: number;
		active_challenges: number;
		total_completions: number;
		total_rewards_claimed: number;
		points_issued_30d: number;
		points_redeemed_30d: number;
	}

	interface LoyaltyTier {
		id: string;
		name: string;
		name_bn?: string | null;
		min_points: number;
		multiplier: number;
		benefits?: string[] | string | null;
		sort_order: number;
		member_count?: number;
	}

	interface Challenge {
		id: string;
		title: string;
		title_bn?: string | null;
		description?: string | null;
		type: string;
		target_action: string;
		target_value: number;
		reward_points: number;
		is_active: boolean;
		starts_at?: string | null;
		ends_at?: string | null;
		created_at?: string;
		participants_count?: number;
		completed_count?: number;
		claimed_count?: number;
	}

	interface LoyaltyAccountRow {
		account_id: string;
		user_id: string;
		full_name: string;
		phone?: string | null;
		email?: string | null;
		tier_id?: string | null;
		tier_name: string;
		tier_name_bn?: string | null;
		available_points: number;
		lifetime_points: number;
		family_pooled: boolean;
		updated_at: string;
	}

	interface LoyaltyTransactionRow {
		id: string;
		account_id: string;
		user_id: string;
		full_name: string;
		phone?: string | null;
		type: string;
		points: number;
		balance_after: number;
		reference_type?: string | null;
		description?: string | null;
		created_at: string;
	}

	let isBn = $derived(i18n.locale === 'bn');
	let activeTab = $state<'tiers' | 'challenges' | 'members' | 'ledger'>('tiers');

	let loading = $state(true);
	let stats = $state<LoyaltyStats>({
		total_members: 0,
		active_members: 0,
		family_pooled_members: 0,
		available_points_sum: 0,
		lifetime_points_sum: 0,
		total_tiers: 0,
		total_challenges: 0,
		active_challenges: 0,
		total_completions: 0,
		total_rewards_claimed: 0,
		points_issued_30d: 0,
		points_redeemed_30d: 0
	});
	let tiers = $state<LoyaltyTier[]>([]);
	let challenges = $state<Challenge[]>([]);

	// Challenge filters
	let chSearch = $state('');
	let chStatusFilter = $state<'all' | 'active' | 'paused' | 'expired'>('all');
	let togglingId = $state<string | null>(null);

	// Members tab state
	let membersLoading = $state(false);
	let members = $state<LoyaltyAccountRow[]>([]);
	let membersTotal = $state(0);
	let membersQuery = $state('');
	let membersTierFilter = $state('all');
	let membersPage = $state(0);
	const MEMBERS_LIMIT = 25;

	// Ledger tab state
	let ledgerLoading = $state(false);
	let transactions = $state<LoyaltyTransactionRow[]>([]);
	let ledgerTotal = $state(0);
	let ledgerQuery = $state('');
	let ledgerTypeFilter = $state('all');
	let ledgerPage = $state(0);
	const LEDGER_LIMIT = 30;

	// Tier Modal
	let tierModalOpen = $state(false);
	let editingTierId = $state<string | null>(null);
	let tName = $state('');
	let tNameBn = $state('');
	let tMinPoints = $state(0);
	let tMultiplier = $state(1.0);
	let tSortOrder = $state(1);
	let tBenefitsText = $state('');
	let savingTier = $state(false);

	// Challenge Modal
	let chModalOpen = $state(false);
	let editingChId = $state<string | null>(null);
	let cTitle = $state('');
	let cTitleBn = $state('');
	let cDesc = $state('');
	let cType = $state('weekly');
	let cAction = $state('orders');
	let cTarget = $state(3);
	let cReward = $state(100);
	let cEndsAt = $state('');
	let cActive = $state(true);
	let savingCh = $state(false);

	// Adjust Points Modal
	let adjustModalOpen = $state(false);
	let adjustTarget = $state<LoyaltyAccountRow | null>(null);
	let adjustMode = $state<'credit' | 'debit'>('credit');
	let adjustPoints = $state(100);
	let adjustReason = $state('');
	let savingAdjust = $state(false);

	// Delete Confirmation Dialog
	let deleteTarget = $state<{ kind: 'tier' | 'challenge'; id: string; label: string } | null>(null);
	let deleting = $state(false);

	function parseBenefits(raw: LoyaltyTier['benefits']): string[] {
		if (!raw) return [];
		if (Array.isArray(raw)) return raw.map((x) => String(x).trim()).filter(Boolean);
		if (typeof raw === 'string') {
			try {
				const parsed = JSON.parse(raw);
				return Array.isArray(parsed) ? parsed.map((x) => String(x).trim()).filter(Boolean) : [];
			} catch {
				return [];
			}
		}
		return [];
	}

	function isChallengeExpired(ch: Challenge): boolean {
		if (!ch.ends_at) return false;
		return new Date(ch.ends_at).getTime() < Date.now();
	}

	function formatShortDate(iso?: string | null): string {
		if (!iso) return isBn ? 'সীমাহীন' : 'No expiry';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleDateString(isBn ? 'bn-BD' : 'en-US', {
			year: 'numeric',
			month: 'short',
			day: 'numeric'
		});
	}

	function formatDateTime(iso?: string | null): string {
		if (!iso) return '—';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '—';
		return d.toLocaleString(isBn ? 'bn-BD' : 'en-US', {
			month: 'short',
			day: 'numeric',
			hour: '2-digit',
			minute: '2-digit'
		});
	}

	function toDateInputValue(iso?: string | null): string {
		if (!iso) return '';
		const d = new Date(iso);
		if (Number.isNaN(d.getTime())) return '';
		return d.toISOString().slice(0, 10);
	}

	function getTierAccent(name: string): { badge: string; iconBg: string; border: string } {
		const low = name.toLowerCase();
		if (low.includes('platinum') || low.includes('diamond')) {
			return {
				badge: 'bg-indigo-100 text-indigo-800 dark:bg-indigo-950/70 dark:text-indigo-300',
				iconBg: 'bg-indigo-100 text-indigo-600 dark:bg-indigo-950/60 dark:text-indigo-400',
				border: 'border-indigo-200/80 dark:border-indigo-900/60'
			};
		}
		if (low.includes('gold')) {
			return {
				badge: 'bg-amber-100 text-amber-800 dark:bg-amber-950/70 dark:text-amber-300',
				iconBg: 'bg-amber-100 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400',
				border: 'border-amber-200/80 dark:border-amber-900/60'
			};
		}
		if (low.includes('silver')) {
			return {
				badge: 'bg-slate-200 text-slate-800 dark:bg-slate-800 dark:text-slate-200',
				iconBg: 'bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-300',
				border: 'border-slate-200 dark:border-slate-700'
			};
		}
		return {
			badge: 'bg-orange-100 text-orange-800 dark:bg-orange-950/70 dark:text-orange-300',
			iconBg: 'bg-orange-100 text-orange-600 dark:bg-orange-950/60 dark:text-orange-400',
			border: 'border-orange-200/80 dark:border-orange-900/60'
		};
	}

	function cadenceLabel(type: string): string {
		const map: Record<string, { en: string; bn: string }> = {
			daily: { en: 'Daily', bn: 'দৈনিক' },
			weekly: { en: 'Weekly', bn: 'সাপ্তাহিক' },
			monthly: { en: 'Monthly', bn: 'মাসিক' },
			milestone: { en: 'Milestone', bn: 'মাইলস্টোন' },
			streak: { en: 'Streak', bn: 'স্ট্রিক' }
		};
		const item = map[type] ?? { en: type, bn: type };
		return isBn ? item.bn : item.en;
	}

	function actionLabel(action: string): string {
		const map: Record<string, { en: string; bn: string }> = {
			orders: { en: 'Orders Completed', bn: 'অর্ডার সম্পন্ন' },
			daily_checkin: { en: 'Daily Check-In', bn: 'দৈনিক চেক-ইন' },
			referral: { en: 'Successful Referrals', bn: 'রেফারেল' },
			review: { en: 'Verified Reviews', bn: 'রিভিউ' }
		};
		const item = map[action] ?? { en: action, bn: action };
		return isBn ? item.bn : item.en;
	}

	function txTypeLabel(type: string): string {
		const map: Record<string, { en: string; bn: string }> = {
			earn: { en: 'Earn', bn: 'অর্জন' },
			redeem: { en: 'Redeem', bn: 'রিডিম' },
			bonus: { en: 'Bonus', bn: 'বোনাস' },
			adjustment: { en: 'Admin Adjust', bn: 'অ্যাডমিন অ্যাডজাস্ট' },
			referral: { en: 'Referral', bn: 'রেফারেল' },
			game: { en: 'Game', bn: 'গেম' },
			expire: { en: 'Expired', bn: 'মেয়াদোত্তীর্ণ' }
		};
		const item = map[type] ?? { en: type, bn: type };
		return isBn ? item.bn : item.en;
	}

	let filteredChallenges = $derived.by(() => {
		const q = chSearch.trim().toLowerCase();
		return challenges.filter((ch) => {
			const expired = isChallengeExpired(ch);
			if (chStatusFilter === 'active' && (!ch.is_active || expired)) return false;
			if (chStatusFilter === 'paused' && ch.is_active) return false;
			if (chStatusFilter === 'expired' && !expired) return false;
			if (!q) return true;
			const hay = `${ch.title} ${ch.title_bn ?? ''} ${ch.description ?? ''} ${ch.type} ${ch.target_action}`.toLowerCase();
			return hay.includes(q);
		});
	});

	async function loadCore() {
		loading = true;
		try {
			const [sRes, tRes, cRes] = await Promise.all([
				api.get<LoyaltyStats>('/admin/loyalty/stats'),
				api.get<LoyaltyTier[]>('/admin/loyalty/tiers'),
				api.get<Challenge[]>('/admin/loyalty/challenges')
			]);
			if (sRes.data) stats = sRes.data;
			tiers = Array.isArray(tRes.data) ? tRes.data : [];
			challenges = Array.isArray(cRes.data) ? cRes.data : [];
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'লয়ালটি ডাটা লোড ব্যর্থ হয়েছে' : 'Failed to load loyalty data'));
		} finally {
			loading = false;
		}
	}

	async function loadMembers(resetPage = false) {
		if (resetPage) membersPage = 0;
		membersLoading = true;
		try {
			const params = new URLSearchParams({
				limit: String(MEMBERS_LIMIT),
				offset: String(membersPage * MEMBERS_LIMIT)
			});
			if (membersQuery.trim()) params.set('q', membersQuery.trim());
			if (membersTierFilter && membersTierFilter !== 'all') params.set('tier_id', membersTierFilter);
			const res = await api.get<{ accounts: LoyaltyAccountRow[]; total: number }>(
				`/admin/loyalty/accounts?${params.toString()}`
			);
			members = res.data?.accounts ?? [];
			membersTotal = res.data?.total ?? 0;
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'মেম্বার তালিকা লোড ব্যর্থ হয়েছে' : 'Failed to load members'));
		} finally {
			membersLoading = false;
		}
	}

	async function loadLedger(resetPage = false) {
		if (resetPage) ledgerPage = 0;
		ledgerLoading = true;
		try {
			const params = new URLSearchParams({
				limit: String(LEDGER_LIMIT),
				offset: String(ledgerPage * LEDGER_LIMIT)
			});
			if (ledgerQuery.trim()) params.set('q', ledgerQuery.trim());
			if (ledgerTypeFilter && ledgerTypeFilter !== 'all') params.set('type', ledgerTypeFilter);
			const res = await api.get<{ transactions: LoyaltyTransactionRow[]; total: number }>(
				`/admin/loyalty/transactions?${params.toString()}`
			);
			transactions = res.data?.transactions ?? [];
			ledgerTotal = res.data?.total ?? 0;
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'লেজার লোড ব্যর্থ হয়েছে' : 'Failed to load ledger'));
		} finally {
			ledgerLoading = false;
		}
	}

	async function refreshAll() {
		await loadCore();
		if (activeTab === 'members') await loadMembers();
		if (activeTab === 'ledger') await loadLedger();
	}

	function switchTab(tab: 'tiers' | 'challenges' | 'members' | 'ledger') {
		activeTab = tab;
		if (tab === 'members' && members.length === 0 && !membersLoading) {
			void loadMembers(true);
		}
		if (tab === 'ledger' && transactions.length === 0 && !ledgerLoading) {
			void loadLedger(true);
		}
	}

	function openTierModal(tier?: LoyaltyTier) {
		if (tier) {
			editingTierId = tier.id;
			tName = tier.name;
			tNameBn = tier.name_bn ?? '';
			tMinPoints = tier.min_points;
			tMultiplier = tier.multiplier;
			tSortOrder = tier.sort_order;
			tBenefitsText = parseBenefits(tier.benefits).join('\n');
		} else {
			editingTierId = null;
			tName = '';
			tNameBn = '';
			tMinPoints = 0;
			tMultiplier = 1.0;
			tSortOrder = tiers.length + 1;
			tBenefitsText = '';
		}
		tierModalOpen = true;
	}

	async function saveTier() {
		if (!tName.trim()) {
			toast.error(isBn ? 'টিয়ারের নাম আবশ্যক' : 'Tier name is required');
			return;
		}
		if (Number(tMinPoints) < 0) {
			toast.error(isBn ? 'মিনিমাম পয়েন্ট ঋণাত্মক হতে পারবে না' : 'Minimum points cannot be negative');
			return;
		}
		const mult = Number(tMultiplier);
		if (Number.isNaN(mult) || mult < 1 || mult > 9.9) {
			toast.error(isBn ? 'মাল্টিপ্লায়ার ১.০ থেকে ৯.৯ এর মধ্যে হতে হবে' : 'Multiplier must be between 1.0 and 9.9');
			return;
		}
		savingTier = true;
		try {
			const payload = {
				name: tName.trim(),
				name_bn: tNameBn.trim(),
				min_points: Math.max(0, Math.round(Number(tMinPoints) || 0)),
				multiplier: Math.round(mult * 10) / 10,
				sort_order: Number(tSortOrder) || 0,
				benefits: tBenefitsText
					.split('\n')
					.map((s) => s.trim())
					.filter(Boolean)
			};
			if (editingTierId) {
				await api.put(`/admin/loyalty/tiers/${editingTierId}`, payload);
				toast.success(isBn ? 'লয়ালটি টিয়ার আপডেট হয়েছে' : 'Loyalty tier updated');
			} else {
				await api.post('/admin/loyalty/tiers', payload);
				toast.success(isBn ? 'নতুন লয়ালটি টিয়ার তৈরি হয়েছে' : 'Loyalty tier created');
			}
			tierModalOpen = false;
			await loadCore();
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'টিয়ার সেভ করা যায়নি' : 'Failed to save tier'));
		} finally {
			savingTier = false;
		}
	}

	function openChallengeModal(ch?: Challenge) {
		if (ch) {
			editingChId = ch.id;
			cTitle = ch.title;
			cTitleBn = ch.title_bn ?? '';
			cDesc = ch.description ?? '';
			cType = ch.type || 'weekly';
			cAction = ch.target_action || 'orders';
			cTarget = ch.target_value;
			cReward = ch.reward_points;
			cEndsAt = toDateInputValue(ch.ends_at);
			cActive = ch.is_active;
		} else {
			editingChId = null;
			cTitle = '';
			cTitleBn = '';
			cDesc = '';
			cType = 'weekly';
			cAction = 'orders';
			cTarget = 3;
			cReward = 100;
			const defEnd = new Date(Date.now() + 30 * 24 * 3600 * 1000);
			cEndsAt = defEnd.toISOString().slice(0, 10);
			cActive = true;
		}
		chModalOpen = true;
	}

	async function saveChallenge() {
		if (!cTitle.trim()) {
			toast.error(isBn ? 'চ্যালেঞ্জের শিরোনাম আবশ্যক' : 'Challenge title is required');
			return;
		}
		savingCh = true;
		try {
			const payload = {
				title: cTitle.trim(),
				title_bn: cTitleBn.trim(),
				description: cDesc.trim(),
				type: cType,
				target_action: cAction,
				target_value: Math.max(1, Math.round(Number(cTarget) || 1)),
				reward_points: Math.max(1, Math.round(Number(cReward) || 50)),
				ends_at: cEndsAt.trim(),
				is_active: cActive
			};
			if (editingChId) {
				await api.put(`/admin/loyalty/challenges/${editingChId}`, payload);
				toast.success(isBn ? 'চ্যালেঞ্জ আপডেট হয়েছে' : 'Challenge updated');
			} else {
				await api.post('/admin/loyalty/challenges', payload);
				toast.success(isBn ? 'নতুন চ্যালেঞ্জ তৈরি হয়েছে' : 'Challenge created');
			}
			chModalOpen = false;
			await loadCore();
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'চ্যালেঞ্জ সেভ করা যায়নি' : 'Failed to save challenge'));
		} finally {
			savingCh = false;
		}
	}

	async function toggleChallenge(ch: Challenge) {
		togglingId = ch.id;
		try {
			await api.patch(`/admin/loyalty/challenges/${ch.id}/toggle`, {});
			toast.success(
				ch.is_active
					? isBn
						? 'চ্যালেঞ্জ পজ করা হয়েছে'
						: 'Challenge paused'
					: isBn
						? 'চ্যালেঞ্জ সক্রিয় করা হয়েছে'
						: 'Challenge activated'
			);
			await loadCore();
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'স্ট্যাটাস পরিবর্তন করা যায়নি' : 'Failed to toggle status'));
		} finally {
			togglingId = null;
		}
	}

	function openAdjustModal(acct: LoyaltyAccountRow) {
		adjustTarget = acct;
		adjustMode = 'credit';
		adjustPoints = 100;
		adjustReason = '';
		adjustModalOpen = true;
	}

	async function submitAdjustPoints() {
		if (!adjustTarget) return;
		const qty = Math.round(Number(adjustPoints) || 0);
		if (qty <= 0) {
			toast.error(isBn ? 'সঠিক পয়েন্ট সংখ্যা লিখুন' : 'Enter a valid positive point amount');
			return;
		}
		if (!adjustReason.trim()) {
			toast.error(isBn ? 'অ্যাডজাস্টমেন্টের কারণ উল্লেখ করা আবশ্যক' : 'Adjustment reason is required');
			return;
		}
		const delta = adjustMode === 'credit' ? qty : -qty;
		if (adjustTarget.available_points + delta < 0) {
			toast.error(
				isBn
					? 'ব্যবহারকারীর বর্তমান ব্যালেন্সের চেয়ে বেশি পয়েন্ট কাটা যাবে না'
					: 'Cannot deduct more points than available balance'
			);
			return;
		}
		savingAdjust = true;
		try {
			await api.post(`/admin/loyalty/accounts/${adjustTarget.user_id}/adjust`, {
				points: delta,
				reason: adjustReason.trim()
			});
			toast.success(isBn ? 'পয়েন্ট সফলভাবে অ্যাডজাস্ট হয়েছে' : 'Points adjusted successfully');
			adjustModalOpen = false;
			adjustTarget = null;
			await Promise.all([loadCore(), loadMembers(), activeTab === 'ledger' ? loadLedger() : Promise.resolve()]);
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'পয়েন্ট অ্যাডজাস্ট করা যায়নি' : 'Failed to adjust points'));
		} finally {
			savingAdjust = false;
		}
	}

	async function confirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			const endpoint =
				deleteTarget.kind === 'tier'
					? `/admin/loyalty/tiers/${deleteTarget.id}`
					: `/admin/loyalty/challenges/${deleteTarget.id}`;
			await api.delete(endpoint);
			toast.success(isBn ? 'সফলভাবে মুছে ফেলা হয়েছে' : 'Deleted successfully');
			deleteTarget = null;
			await loadCore();
		} catch (err: any) {
			toast.error(err?.message || (isBn ? 'মুছে ফেলা যায়নি' : 'Delete failed'));
		} finally {
			deleting = false;
		}
	}

	onMount(() => {
		void loadCore();
	});
</script>

<div class="space-y-6">
	<!-- Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="flex items-center gap-2.5 text-2xl font-bold tracking-tight text-slate-900 dark:text-white">
				<span class="flex h-9 w-9 items-center justify-center rounded-xl bg-amber-100 text-amber-600 dark:bg-amber-950/70 dark:text-amber-400">
					<Crown class="h-5 w-5" />
				</span>
				{isBn ? 'লয়ালটি টিয়ার ও গ্যামিফিকেশন কন্ট্রোল' : 'Loyalty Tiers & Gamification Hub'}
			</h1>
			<p class="mt-1 text-sm text-slate-500 dark:text-slate-400">
				{isBn
					? 'মেম্বারশিপ টিয়ার, পয়েন্ট মাল্টিপ্লায়ার, মিশন, কাস্টমার পয়েন্ট অ্যাডজাস্টমেন্ট ও লেজার পরিচালনা করুন।'
					: 'Manage membership tiers, point multipliers, gamification challenges, customer balances, and audit ledger.'}
			</p>
		</div>
		<div class="flex flex-wrap items-center gap-2">
			<Button variant="outline" size="sm" onclick={refreshAll} disabled={loading}>
				<RefreshCw class="mr-1.5 h-4 w-4 {loading ? 'animate-spin' : ''}" />
				{isBn ? 'রিফ্রেশ' : 'Refresh'}
			</Button>
			{#if activeTab === 'tiers'}
				<Button size="sm" onclick={() => openTierModal()}>
					<Plus class="mr-1.5 h-4 w-4" />
					{isBn ? 'নতুন টিয়ার' : 'Add Tier'}
				</Button>
			{:else if activeTab === 'challenges'}
				<Button size="sm" onclick={() => openChallengeModal()}>
					<Plus class="mr-1.5 h-4 w-4" />
					{isBn ? 'নতুন চ্যালেঞ্জ' : 'Add Challenge'}
				</Button>
			{/if}
		</div>
	</div>

	<!-- KPI Overview Strip -->
	<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
		<Card class="border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<CardContent class="p-4">
				<div class="flex items-center justify-between">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">
						{isBn ? 'মোট লয়ালটি মেম্বার' : 'Total Loyalty Members'}
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg bg-blue-50 text-blue-600 dark:bg-blue-950/60 dark:text-blue-400">
						<Users class="h-4 w-4" />
					</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
					{formatNumber(stats.total_members)}
				</p>
				<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
					{isBn
						? `সক্রিয়: ${formatNumber(stats.active_members)} • ফ্যামিলি পুল: ${formatNumber(stats.family_pooled_members)}`
						: `Active: ${formatNumber(stats.active_members)} • Family Pool: ${formatNumber(stats.family_pooled_members)}`}
				</p>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<CardContent class="p-4">
				<div class="flex items-center justify-between">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">
						{isBn ? 'ব্যবহারযোগ্য পয়েন্ট' : 'Points in Circulation'}
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg bg-amber-50 text-amber-600 dark:bg-amber-950/60 dark:text-amber-400">
						<Sparkles class="h-4 w-4" />
					</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
					{formatNumber(stats.available_points_sum)}
				</p>
				<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
					{isBn
						? `৩০ দিনে ইস্যু: +${formatNumber(stats.points_issued_30d)} • রিডিম: -${formatNumber(stats.points_redeemed_30d)}`
						: `30d Issued: +${formatNumber(stats.points_issued_30d)} • Redeemed: -${formatNumber(stats.points_redeemed_30d)}`}
				</p>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<CardContent class="p-4">
				<div class="flex items-center justify-between">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">
						{isBn ? 'সক্রিয় চ্যালেঞ্জ' : 'Active Challenges'}
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg bg-purple-50 text-purple-600 dark:bg-purple-950/60 dark:text-purple-400">
						<Trophy class="h-4 w-4" />
					</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
					{formatNumber(stats.active_challenges)}
					<span class="text-sm font-normal text-slate-400">/ {formatNumber(stats.total_challenges)}</span>
				</p>
				<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
					{isBn
						? `মোট টিয়ার: ${formatNumber(stats.total_tiers)}`
						: `Total Tiers Configured: ${formatNumber(stats.total_tiers)}`}
				</p>
			</CardContent>
		</Card>

		<Card class="border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<CardContent class="p-4">
				<div class="flex items-center justify-between">
					<span class="text-xs font-medium text-slate-500 dark:text-slate-400">
						{isBn ? 'রিওয়ার্ড ক্লেইম' : 'Rewards Claimed'}
					</span>
					<span class="flex h-8 w-8 items-center justify-center rounded-lg bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400">
						<Gift class="h-4 w-4" />
					</span>
				</div>
				<p class="mt-2 text-2xl font-bold text-slate-900 dark:text-white">
					{formatNumber(stats.total_rewards_claimed)}
				</p>
				<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
					{isBn
						? `মিশন সম্পন্ন: ${formatNumber(stats.total_completions)}`
						: `Total Completions: ${formatNumber(stats.total_completions)}`}
				</p>
			</CardContent>
		</Card>
	</div>

	<!-- Navigation Tabs -->
	<div class="flex flex-wrap items-center gap-1.5 rounded-xl border border-slate-200/80 bg-slate-100/80 p-1 dark:border-slate-800 dark:bg-slate-900/70">
		<button
			type="button"
			onclick={() => switchTab('tiers')}
			class="flex items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium transition-all {activeTab === 'tiers'
				? 'bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
		>
			<Crown class="h-4 w-4" />
			{isBn ? `লয়ালটি টিয়ার (${formatNumber(tiers.length)})` : `Loyalty Tiers (${tiers.length})`}
		</button>
		<button
			type="button"
			onclick={() => switchTab('challenges')}
			class="flex items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium transition-all {activeTab === 'challenges'
				? 'bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
		>
			<Trophy class="h-4 w-4" />
			{isBn ? `চ্যালেঞ্জ ও মিশন (${formatNumber(challenges.length)})` : `Challenges (${challenges.length})`}
		</button>
		<button
			type="button"
			onclick={() => switchTab('members')}
			class="flex items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium transition-all {activeTab === 'members'
				? 'bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
		>
			<Users class="h-4 w-4" />
			{isBn ? 'মেম্বার ও পয়েন্ট' : 'Members & Points'}
		</button>
		<button
			type="button"
			onclick={() => switchTab('ledger')}
			class="flex items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium transition-all {activeTab === 'ledger'
				? 'bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white'
				: 'text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-slate-200'}"
		>
			<History class="h-4 w-4" />
			{isBn ? 'পয়েন্ট লেজার' : 'Points Ledger'}
		</button>
	</div>

	{#if loading && (activeTab === 'tiers' || activeTab === 'challenges')}
		<div class="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
			{#each [1, 2, 3, 4] as _}
				<div class="h-52 animate-pulse rounded-xl border border-slate-200 bg-slate-100/70 dark:border-slate-800 dark:bg-slate-900"></div>
			{/each}
		</div>
	{:else if activeTab === 'tiers'}
		<!-- TAB 1: LOYALTY TIERS -->
		{#if tiers.length === 0}
			<Card class="border-dashed border-slate-300 bg-white dark:border-slate-700 dark:bg-slate-900">
				<CardContent class="flex flex-col items-center justify-center py-14 text-center">
					<Crown class="mb-3 h-10 w-10 text-slate-300 dark:text-slate-600" />
					<h3 class="text-base font-semibold text-slate-900 dark:text-white">
						{isBn ? 'কোনো লয়ালটি টিয়ার পাওয়া যায়নি' : 'No loyalty tiers configured yet'}
					</h3>
					<p class="mt-1 max-w-sm text-sm text-slate-500 dark:text-slate-400">
						{isBn
							? 'প্রথম মেম্বারশিপ টিয়ার তৈরি করুন যাতে কাস্টমাররা পয়েন্ট অর্জন ও আপগ্রেড করতে পারে।'
							: 'Create your first membership tier so customers can earn accelerated points and perks.'}
					</p>
					<Button size="sm" class="mt-4" onclick={() => openTierModal()}>
						<Plus class="mr-1.5 h-4 w-4" />
						{isBn ? 'নতুন টিয়ার যোগ করুন' : 'Create First Tier'}
					</Button>
				</CardContent>
			</Card>
		{:else}
			<div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
				{#each tiers as tier (tier.id)}
					{@const accent = getTierAccent(tier.name)}
					{@const benefits = parseBenefits(tier.benefits)}
					<div class="flex flex-col justify-between rounded-2xl border {accent.border} bg-white p-5 shadow-xs transition hover:shadow-md dark:bg-slate-900">
						<div>
							<div class="flex items-start justify-between gap-2">
								<div class="flex items-center gap-3">
									<div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl {accent.iconBg}">
										<Crown class="h-5 w-5" />
									</div>
									<div>
										<h3 class="font-bold text-slate-900 dark:text-white">
											{isBn ? tier.name_bn || tier.name : tier.name}
										</h3>
										{#if tier.name_bn && !isBn}
											<p class="text-xs text-slate-500 dark:text-slate-400">{tier.name_bn}</p>
										{:else if isBn && tier.name_bn && tier.name !== tier.name_bn}
											<p class="text-xs text-slate-500 dark:text-slate-400">{tier.name}</p>
										{/if}
									</div>
								</div>
								<span class="rounded-full px-2.5 py-1 text-xs font-bold {accent.badge}">
									{tier.multiplier.toFixed(1)}x
								</span>
							</div>

							<div class="mt-4 grid grid-cols-2 gap-2 rounded-xl bg-slate-50 p-3 dark:bg-slate-800/60">
								<div>
									<p class="text-[11px] font-medium text-slate-500 dark:text-slate-400">
										{isBn ? 'মিনিমাম পয়েন্ট' : 'Min Points'}
									</p>
									<p class="mt-0.5 text-sm font-bold text-slate-900 dark:text-white">
										{formatNumber(tier.min_points)}
									</p>
								</div>
								<div>
									<p class="text-[11px] font-medium text-slate-500 dark:text-slate-400">
										{isBn ? 'মেম্বার সংখ্যা' : 'Members'}
									</p>
									<p class="mt-0.5 text-sm font-bold text-slate-900 dark:text-white">
										{formatNumber(tier.member_count ?? 0)}
									</p>
								</div>
							</div>

							<!-- Benefits List -->
							<div class="mt-4">
								<p class="mb-2 text-[11px] font-semibold tracking-wider text-slate-400 uppercase dark:text-slate-500">
									{isBn ? 'সুবিধাসমূহ' : 'Tier Benefits'}
								</p>
								{#if benefits.length > 0}
									<ul class="space-y-1.5">
										{#each benefits as perk}
											<li class="flex items-start gap-2 text-xs text-slate-600 dark:text-slate-300">
												<CheckCircle2 class="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-500" />
												<span>{perk}</span>
											</li>
										{/each}
									</ul>
								{:else}
									<p class="text-xs italic text-slate-400 dark:text-slate-500">
										{isBn ? 'কোনো সুবিধা যুক্ত করা হয়নি' : 'No benefits listed yet'}
									</p>
								{/if}
							</div>
						</div>

						<div class="mt-5 flex items-center gap-2 border-t border-slate-100 pt-3 dark:border-slate-800">
							<Button variant="outline" size="sm" class="flex-1" onclick={() => openTierModal(tier)}>
								<Pencil class="mr-1.5 h-3.5 w-3.5" />
								{isBn ? 'এডিট' : 'Edit'}
							</Button>
							<Button
								variant="ghost"
								size="icon"
								class="h-8 w-8 text-red-600 hover:bg-red-50 hover:text-red-700 dark:text-red-400 dark:hover:bg-red-950/50"
								onclick={() => (deleteTarget = { kind: 'tier', id: tier.id, label: tier.name })}
								aria-label={isBn ? 'টিয়ার মুছুন' : 'Delete tier'}
							>
								<Trash2 class="h-4 w-4" />
							</Button>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	{:else if activeTab === 'challenges'}
		<!-- TAB 2: CHALLENGES & MISSIONS -->
		<div class="flex flex-wrap items-center gap-3">
			<div class="relative min-w-[220px] flex-1">
				<Search class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
				<input
					type="text"
					bind:value={chSearch}
					placeholder={isBn ? 'চ্যালেঞ্জ খুঁজুন...' : 'Search challenges by title or action...'}
					class="w-full rounded-xl border border-slate-200 bg-white py-2 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
				/>
			</div>
			<Select.Root type="single" bind:value={chStatusFilter}>
				<Select.Trigger class="w-[180px] rounded-xl bg-white dark:border-slate-700 dark:bg-slate-900">
					{#if chStatusFilter === 'all'}
						{isBn ? 'সব স্ট্যাটাস' : 'All Statuses'}
					{:else if chStatusFilter === 'active'}
						{isBn ? 'সক্রিয় (Live)' : 'Active (Live)'}
					{:else if chStatusFilter === 'paused'}
						{isBn ? 'পজ করা (Paused)' : 'Paused'}
					{:else}
						{isBn ? 'মেয়াদোত্তীর্ণ (Expired)' : 'Expired'}
					{/if}
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="all" label={isBn ? 'সব স্ট্যাটাস' : 'All Statuses'}>
						{isBn ? 'সব স্ট্যাটাস' : 'All Statuses'}
					</Select.Item>
					<Select.Item value="active" label={isBn ? 'সক্রিয় (Live)' : 'Active (Live)'}>
						{isBn ? 'সক্রিয় (Live)' : 'Active (Live)'}
					</Select.Item>
					<Select.Item value="paused" label={isBn ? 'পজ করা (Paused)' : 'Paused'}>
						{isBn ? 'পজ করা (Paused)' : 'Paused'}
					</Select.Item>
					<Select.Item value="expired" label={isBn ? 'মেয়াদোত্তীর্ণ (Expired)' : 'Expired'}>
						{isBn ? 'মেয়াদোত্তীর্ণ (Expired)' : 'Expired'}
					</Select.Item>
				</Select.Content>
			</Select.Root>
		</div>

		{#if filteredChallenges.length === 0}
			<Card class="border-dashed border-slate-300 bg-white dark:border-slate-700 dark:bg-slate-900">
				<CardContent class="flex flex-col items-center justify-center py-14 text-center">
					<Trophy class="mb-3 h-10 w-10 text-slate-300 dark:text-slate-600" />
					<h3 class="text-base font-semibold text-slate-900 dark:text-white">
						{isBn ? 'কোনো চ্যালেঞ্জ পাওয়া যায়নি' : 'No challenges match your filter'}
					</h3>
					<p class="mt-1 max-w-sm text-sm text-slate-500 dark:text-slate-400">
						{isBn
							? 'কাস্টমারদের এনগেজমেন্ট বাড়াতে নতুন ডেইলি, উইকলি বা স্ট্রিক মিশন তৈরি করুন।'
							: 'Launch a daily, weekly, or milestone mission to boost customer retention and orders.'}
					</p>
					<Button size="sm" class="mt-4" onclick={() => openChallengeModal()}>
						<Plus class="mr-1.5 h-4 w-4" />
						{isBn ? 'নতুন চ্যালেঞ্জ তৈরি করুন' : 'Create Challenge'}
					</Button>
				</CardContent>
			</Card>
		{:else}
			<div class="grid gap-4 md:grid-cols-2">
				{#each filteredChallenges as ch (ch.id)}
					{@const expired = isChallengeExpired(ch)}
					<div class="flex flex-col justify-between rounded-2xl border border-slate-200/80 bg-white p-5 shadow-xs transition hover:shadow-md dark:border-slate-800 dark:bg-slate-900">
						<div>
							<div class="flex items-start justify-between gap-3">
								<div class="min-w-0 flex-1">
									<div class="flex flex-wrap items-center gap-1.5">
										<Badge variant="secondary" class="text-[11px] font-semibold">
											{cadenceLabel(ch.type)}
										</Badge>
										<Badge variant="outline" class="text-[11px] font-medium">
											{actionLabel(ch.target_action)}
										</Badge>
										{#if expired}
											<span class="rounded-full bg-rose-100 px-2 py-0.5 text-[11px] font-semibold text-rose-700 dark:bg-rose-950/70 dark:text-rose-300">
												{isBn ? 'মেয়াদোত্তীর্ণ' : 'Expired'}
											</span>
										{:else if ch.is_active}
											<span class="rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300">
												{isBn ? 'সক্রিয়' : 'Live'}
											</span>
										{:else}
											<span class="rounded-full bg-slate-200 px-2 py-0.5 text-[11px] font-semibold text-slate-700 dark:bg-slate-800 dark:text-slate-300">
												{isBn ? 'পজ করা' : 'Paused'}
											</span>
										{/if}
									</div>
									<h3 class="mt-2 truncate text-base font-bold text-slate-900 dark:text-white">
										{isBn ? ch.title_bn || ch.title : ch.title}
									</h3>
									{#if ch.description}
										<p class="mt-1 line-clamp-2 text-xs text-slate-500 dark:text-slate-400">
											{ch.description}
										</p>
									{/if}
								</div>
								<div class="shrink-0 rounded-xl bg-amber-50 px-3 py-2 text-right dark:bg-amber-950/50">
									<p class="text-[10px] font-semibold tracking-wide text-amber-600 uppercase dark:text-amber-400">
										{isBn ? 'রিওয়ার্ড' : 'Reward'}
									</p>
									<p class="text-base font-extrabold text-amber-700 dark:text-amber-300">
										+{formatNumber(ch.reward_points)}
									</p>
								</div>
							</div>

							<div class="mt-4 grid grid-cols-3 gap-2 rounded-xl bg-slate-50 p-3 text-center dark:bg-slate-800/60">
								<div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400">
										{isBn ? 'লক্ষ্যমাত্রা' : 'Target'}
									</p>
									<p class="mt-0.5 text-sm font-bold text-slate-900 dark:text-white">
										{formatNumber(ch.target_value)}
									</p>
								</div>
								<div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400">
										{isBn ? 'অংশগ্রহণকারী' : 'Participants'}
									</p>
									<p class="mt-0.5 text-sm font-bold text-slate-900 dark:text-white">
										{formatNumber(ch.participants_count ?? 0)}
									</p>
								</div>
								<div>
									<p class="text-[11px] text-slate-500 dark:text-slate-400">
										{isBn ? 'ক্লেইম হয়েছে' : 'Claimed'}
									</p>
									<p class="mt-0.5 text-sm font-bold text-emerald-600 dark:text-emerald-400">
										{formatNumber(ch.claimed_count ?? 0)}
									</p>
								</div>
							</div>
						</div>

						<div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-slate-100 pt-3 dark:border-slate-800">
							<span class="flex items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400">
								<Calendar class="h-3.5 w-3.5" />
								{isBn ? 'মেয়াদ:' : 'Ends:'} {formatShortDate(ch.ends_at)}
							</span>
							<div class="flex items-center gap-1.5">
								<Button
									variant="outline"
									size="sm"
									disabled={togglingId === ch.id}
									onclick={() => toggleChallenge(ch)}
								>
									{#if togglingId === ch.id}
										<Loader2 class="mr-1.5 h-3.5 w-3.5 animate-spin" />
									{:else if ch.is_active}
										<ToggleRight class="mr-1.5 h-4 w-4 text-emerald-600 dark:text-emerald-400" />
									{:else}
										<ToggleLeft class="mr-1.5 h-4 w-4 text-slate-400" />
									{/if}
									{ch.is_active ? (isBn ? 'পজ করুন' : 'Pause') : isBn ? 'চালু করুন' : 'Activate'}
								</Button>
								<Button variant="outline" size="icon" class="h-8 w-8" onclick={() => openChallengeModal(ch)} aria-label={isBn ? 'এডিট' : 'Edit'}>
									<Pencil class="h-3.5 w-3.5" />
								</Button>
								<Button
									variant="ghost"
									size="icon"
									class="h-8 w-8 text-red-600 hover:bg-red-50 hover:text-red-700 dark:text-red-400 dark:hover:bg-red-950/50"
									onclick={() => (deleteTarget = { kind: 'challenge', id: ch.id, label: ch.title })}
									aria-label={isBn ? 'মুছুন' : 'Delete'}
								>
									<Trash2 class="h-3.5 w-3.5" />
								</Button>
							</div>
						</div>
					</div>
				{/each}
			</div>
		{/if}
	{:else if activeTab === 'members'}
		<!-- TAB 3: MEMBERS & MANUAL POINT ADJUSTMENT -->
		<div class="flex flex-wrap items-center gap-3">
			<div class="relative min-w-[240px] flex-1">
				<Search class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
				<input
					type="text"
					bind:value={membersQuery}
					onkeydown={(e) => e.key === 'Enter' && loadMembers(true)}
					placeholder={isBn ? 'নাম, ফোন বা ইমেইল দিয়ে খুঁজুন...' : 'Search member by name, phone, or email...'}
					class="w-full rounded-xl border border-slate-200 bg-white py-2 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
				/>
			</div>
			<Select.Root
				type="single"
				bind:value={membersTierFilter}
				onValueChange={() => loadMembers(true)}
			>
				<Select.Trigger class="w-[190px] rounded-xl bg-white dark:border-slate-700 dark:bg-slate-900">
					{#if membersTierFilter === 'all'}
						{isBn ? 'সব টিয়ার' : 'All Tiers'}
					{:else}
						{tiers.find((t) => t.id === membersTierFilter)?.name ?? (isBn ? 'টিয়ার' : 'Tier')}
					{/if}
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="all" label={isBn ? 'সব টিয়ার' : 'All Tiers'}>
						{isBn ? 'সব টিয়ার' : 'All Tiers'}
					</Select.Item>
					{#each tiers as t}
						<Select.Item value={t.id} label={isBn ? t.name_bn || t.name : t.name}>
							{isBn ? t.name_bn || t.name : t.name}
						</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Button size="sm" variant="outline" onclick={() => loadMembers(true)} disabled={membersLoading}>
				<Search class="mr-1.5 h-3.5 w-3.5" />
				{isBn ? 'খুঁজুন' : 'Search'}
			</Button>
		</div>

		<Card class="overflow-hidden border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm">
					<thead class="border-b border-slate-200 bg-slate-50/80 text-xs font-semibold text-slate-500 uppercase dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-400">
						<tr>
							<th class="px-4 py-3">{isBn ? 'কাস্টমার' : 'Member'}</th>
							<th class="px-4 py-3">{isBn ? 'টিয়ার' : 'Tier'}</th>
							<th class="px-4 py-3 text-right">{isBn ? 'ব্যবহারযোগ্য পয়েন্ট' : 'Available'}</th>
							<th class="px-4 py-3 text-right">{isBn ? 'লাইফটাইম পয়েন্ট' : 'Lifetime'}</th>
							<th class="px-4 py-3">{isBn ? 'ফ্যামিলি পুল' : 'Family Pool'}</th>
							<th class="px-4 py-3 text-right">{isBn ? 'অ্যাকশন' : 'Action'}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
						{#if membersLoading}
							<tr>
								<td colspan="6" class="px-4 py-12 text-center text-slate-400">
									<Loader2 class="mx-auto h-5 w-5 animate-spin" />
								</td>
							</tr>
						{:else if members.length === 0}
							<tr>
								<td colspan="6" class="px-4 py-12 text-center text-slate-500 dark:text-slate-400">
									{isBn ? 'কোনো লয়ালটি মেম্বার পাওয়া যায়নি' : 'No loyalty members found'}
								</td>
							</tr>
						{:else}
							{#each members as m (m.account_id)}
								{@const accent = getTierAccent(m.tier_name)}
								<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
									<td class="px-4 py-3">
										<p class="font-semibold text-slate-900 dark:text-white">{m.full_name}</p>
										<p class="text-xs text-slate-500 dark:text-slate-400">
											{m.phone || m.email || m.user_id.slice(0, 8)}
										</p>
									</td>
									<td class="px-4 py-3">
										<span class="inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold {accent.badge}">
											<Crown class="h-3 w-3" />
											{isBn ? m.tier_name_bn || m.tier_name : m.tier_name}
										</span>
									</td>
									<td class="px-4 py-3 text-right font-bold text-slate-900 dark:text-white">
										{formatNumber(m.available_points)}
									</td>
									<td class="px-4 py-3 text-right text-slate-600 dark:text-slate-300">
										{formatNumber(m.lifetime_points)}
									</td>
									<td class="px-4 py-3">
										{#if m.family_pooled}
											<Badge variant="secondary" class="bg-emerald-100 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300">
												{isBn ? 'যুক্ত' : 'Enabled'}
											</Badge>
										{:else}
											<span class="text-xs text-slate-400">{isBn ? 'বন্ধ' : 'Off'}</span>
										{/if}
									</td>
									<td class="px-4 py-3 text-right">
										<Button size="sm" variant="outline" onclick={() => openAdjustModal(m)}>
											<SlidersHorizontal class="mr-1.5 h-3.5 w-3.5" />
											{isBn ? 'পয়েন্ট অ্যাডজাস্ট' : 'Adjust Points'}
										</Button>
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>
			{#if membersTotal > MEMBERS_LIMIT}
				<div class="flex items-center justify-between border-t border-slate-100 px-4 py-3 text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
					<span>
						{isBn
							? `মোট ${formatNumber(membersTotal)} জন মেম্বার`
							: `Showing ${membersPage * MEMBERS_LIMIT + 1}–${Math.min((membersPage + 1) * MEMBERS_LIMIT, membersTotal)} of ${membersTotal}`}
					</span>
					<div class="flex items-center gap-1.5">
						<Button
							size="sm"
							variant="outline"
							disabled={membersPage === 0 || membersLoading}
							onclick={() => {
								membersPage -= 1;
								void loadMembers();
							}}
						>
							<ChevronLeft class="h-4 w-4" />
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={(membersPage + 1) * MEMBERS_LIMIT >= membersTotal || membersLoading}
							onclick={() => {
								membersPage += 1;
								void loadMembers();
							}}
						>
							<ChevronRight class="h-4 w-4" />
						</Button>
					</div>
				</div>
			{/if}
		</Card>
	{:else}
		<!-- TAB 4: POINTS LEDGER -->
		<div class="flex flex-wrap items-center gap-3">
			<div class="relative min-w-[240px] flex-1">
				<Search class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400" />
				<input
					type="text"
					bind:value={ledgerQuery}
					onkeydown={(e) => e.key === 'Enter' && loadLedger(true)}
					placeholder={isBn ? 'ইউজার, ফোন বা বিবরণ খুঁজুন...' : 'Search by user, phone, or description...'}
					class="w-full rounded-xl border border-slate-200 bg-white py-2 pr-3 pl-9 text-sm text-slate-900 placeholder:text-slate-400 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
				/>
			</div>
			<Select.Root
				type="single"
				bind:value={ledgerTypeFilter}
				onValueChange={() => loadLedger(true)}
			>
				<Select.Trigger class="w-[180px] rounded-xl bg-white dark:border-slate-700 dark:bg-slate-900">
					{ledgerTypeFilter === 'all' ? (isBn ? 'সব ধরন' : 'All Types') : txTypeLabel(ledgerTypeFilter)}
				</Select.Trigger>
				<Select.Content>
					<Select.Item value="all" label={isBn ? 'সব ধরন' : 'All Types'}>
						{isBn ? 'সব ধরন' : 'All Types'}
					</Select.Item>
					{#each ['earn', 'redeem', 'bonus', 'adjustment', 'referral', 'game', 'expire'] as t}
						<Select.Item value={t} label={txTypeLabel(t)}>{txTypeLabel(t)}</Select.Item>
					{/each}
				</Select.Content>
			</Select.Root>
			<Button size="sm" variant="outline" onclick={() => loadLedger(true)} disabled={ledgerLoading}>
				<Search class="mr-1.5 h-3.5 w-3.5" />
				{isBn ? 'খুঁজুন' : 'Filter'}
			</Button>
		</div>

		<Card class="overflow-hidden border-slate-200/80 bg-white dark:border-slate-800 dark:bg-slate-900">
			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm">
					<thead class="border-b border-slate-200 bg-slate-50/80 text-xs font-semibold text-slate-500 uppercase dark:border-slate-800 dark:bg-slate-950/60 dark:text-slate-400">
						<tr>
							<th class="px-4 py-3">{isBn ? 'সময়' : 'Date'}</th>
							<th class="px-4 py-3">{isBn ? 'কাস্টমার' : 'Member'}</th>
							<th class="px-4 py-3">{isBn ? 'ধরন' : 'Type'}</th>
							<th class="px-4 py-3">{isBn ? 'বিবরণ' : 'Description'}</th>
							<th class="px-4 py-3 text-right">{isBn ? 'পয়েন্ট' : 'Points'}</th>
							<th class="px-4 py-3 text-right">{isBn ? 'ব্যালেন্স' : 'Balance After'}</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-slate-100 dark:divide-slate-800">
						{#if ledgerLoading}
							<tr>
								<td colspan="6" class="px-4 py-12 text-center text-slate-400">
									<Loader2 class="mx-auto h-5 w-5 animate-spin" />
								</td>
							</tr>
						{:else if transactions.length === 0}
							<tr>
								<td colspan="6" class="px-4 py-12 text-center text-slate-500 dark:text-slate-400">
									{isBn ? 'এখনো কোনো পয়েন্ট ট্রানজ্যাকশন রেকর্ড হয়নি' : 'No point transactions recorded yet'}
								</td>
							</tr>
						{:else}
							{#each transactions as tx (tx.id)}
								<tr class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
									<td class="px-4 py-3 whitespace-nowrap text-xs text-slate-500 dark:text-slate-400">
										<span class="flex items-center gap-1.5">
											<Clock class="h-3.5 w-3.5" />
											{formatDateTime(tx.created_at)}
										</span>
									</td>
									<td class="px-4 py-3">
										<p class="font-medium text-slate-900 dark:text-white">{tx.full_name}</p>
										{#if tx.phone}
											<p class="text-xs text-slate-400">{tx.phone}</p>
										{/if}
									</td>
									<td class="px-4 py-3">
										<Badge variant="outline" class="text-[11px]">{txTypeLabel(tx.type)}</Badge>
									</td>
									<td class="max-w-xs truncate px-4 py-3 text-xs text-slate-600 dark:text-slate-300">
										{tx.description || '—'}
									</td>
									<td class="px-4 py-3 text-right font-bold whitespace-nowrap">
										{#if tx.points >= 0}
											<span class="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400">
												<ArrowUpRight class="h-3.5 w-3.5" />+{formatNumber(tx.points)}
											</span>
										{:else}
											<span class="inline-flex items-center gap-0.5 text-rose-600 dark:text-rose-400">
												<ArrowDownRight class="h-3.5 w-3.5" />{formatNumber(tx.points)}
											</span>
										{/if}
									</td>
									<td class="px-4 py-3 text-right font-medium text-slate-700 dark:text-slate-200">
										{formatNumber(tx.balance_after)}
									</td>
								</tr>
							{/each}
						{/if}
					</tbody>
				</table>
			</div>
			{#if ledgerTotal > LEDGER_LIMIT}
				<div class="flex items-center justify-between border-t border-slate-100 px-4 py-3 text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
					<span>
						{isBn
							? `মোট ${formatNumber(ledgerTotal)} টি ট্রানজ্যাকশন`
							: `Showing ${ledgerPage * LEDGER_LIMIT + 1}–${Math.min((ledgerPage + 1) * LEDGER_LIMIT, ledgerTotal)} of ${ledgerTotal}`}
					</span>
					<div class="flex items-center gap-1.5">
						<Button
							size="sm"
							variant="outline"
							disabled={ledgerPage === 0 || ledgerLoading}
							onclick={() => {
								ledgerPage -= 1;
								void loadLedger();
							}}
						>
							<ChevronLeft class="h-4 w-4" />
						</Button>
						<Button
							size="sm"
							variant="outline"
							disabled={(ledgerPage + 1) * LEDGER_LIMIT >= ledgerTotal || ledgerLoading}
							onclick={() => {
								ledgerPage += 1;
								void loadLedger();
							}}
						>
							<ChevronRight class="h-4 w-4" />
						</Button>
					</div>
				</div>
			{/if}
		</Card>
	{/if}
</div>

<!-- Tier Upsert Modal -->
<Dialog.Root bind:open={tierModalOpen}>
	<Dialog.Content class="max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<Crown class="h-5 w-5 text-amber-500" />
				{editingTierId
					? isBn
						? 'লয়ালটি টিয়ার এডিট করুন'
						: 'Edit Loyalty Tier'
					: isBn
						? 'নতুন লয়ালটি টিয়ার তৈরি করুন'
						: 'Create Loyalty Tier'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-4 py-2">
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-name">
						{isBn ? 'টিয়ারের নাম (ইংরেজি) *' : 'Tier Name (EN) *'}
					</label>
					<input
						id="tier-name"
						bind:value={tName}
						placeholder="e.g. Gold"
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-name-bn">
						{isBn ? 'টিয়ারের নাম (বাংলা)' : 'Tier Name (BN)'}
					</label>
					<input
						id="tier-name-bn"
						bind:value={tNameBn}
						placeholder="যেমন: গোল্ড"
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
			</div>
			<div class="grid grid-cols-3 gap-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-min">
						{isBn ? 'মিনিমাম পয়েন্ট' : 'Min Points'}
					</label>
					<input
						id="tier-min"
						type="number"
						min="0"
						bind:value={tMinPoints}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-mult">
						{isBn ? 'মাল্টিপ্লায়ার (1.0–9.9)' : 'Multiplier (1.0–9.9)'}
					</label>
					<input
						id="tier-mult"
						type="number"
						step="0.1"
						min="1"
						max="9.9"
						bind:value={tMultiplier}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-sort">
						{isBn ? 'ক্রম (Sort)' : 'Sort Order'}
					</label>
					<input
						id="tier-sort"
						type="number"
						min="0"
						bind:value={tSortOrder}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
			</div>
			<div>
				<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="tier-benefits">
					{isBn ? 'টিয়ারের সুবিধাসমূহ (প্রতি লাইনে একটি)' : 'Tier Benefits (one per line)'}
				</label>
				<textarea
					id="tier-benefits"
					rows="4"
					bind:value={tBenefitsText}
					placeholder={isBn
						? 'ফ্রি ডেলিভারি\nপ্রায়োরিটি সাপোর্ট\n১.৫x পয়েন্ট বোনাস'
						: 'Free delivery on orders above 300 BDT\nPriority customer support\nEarly access to flash deals'}
					class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
				></textarea>
			</div>
		</div>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (tierModalOpen = false)}>
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button onclick={saveTier} disabled={savingTier}>
				{#if savingTier}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{/if}
				{savingTier ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : isBn ? 'সেভ করুন' : 'Save Tier'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Challenge Upsert Modal -->
<Dialog.Root bind:open={chModalOpen}>
	<Dialog.Content class="max-w-lg">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<Trophy class="h-5 w-5 text-purple-500" />
				{editingChId
					? isBn
						? 'চ্যালেঞ্জ এডিট করুন'
						: 'Edit Challenge'
					: isBn
						? 'নতুন গ্যামিফিকেশন চ্যালেঞ্জ'
						: 'Create Gamification Challenge'}
			</Dialog.Title>
		</Dialog.Header>
		<div class="space-y-4 py-2">
			<div class="grid grid-cols-2 gap-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-title">
						{isBn ? 'শিরোনাম (ইংরেজি) *' : 'Title (EN) *'}
					</label>
					<input
						id="ch-title"
						bind:value={cTitle}
						placeholder="Weekly 3 Orders Sprint"
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-title-bn">
						{isBn ? 'শিরোনাম (বাংলা)' : 'Title (BN)'}
					</label>
					<input
						id="ch-title-bn"
						bind:value={cTitleBn}
						placeholder="সাপ্তাহিক ৩ অর্ডার মিশন"
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
			</div>
			<div>
				<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-desc">
					{isBn ? 'সংক্ষিপ্ত বিবরণ' : 'Description'}
				</label>
				<input
					id="ch-desc"
					bind:value={cDesc}
					placeholder={isBn ? 'যেকোনো স্টোর থেকে ৩টি অর্ডার সম্পন্ন করে বোনাস জিতুন' : 'Complete 3 orders from any merchant to unlock bonus points'}
					class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
				/>
			</div>
			<div class="grid grid-cols-2 gap-3">
				<div>
					<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">
						{isBn ? 'সময়কাল (Cadence)' : 'Cadence'}
					</span>
					<Select.Root type="single" bind:value={cType}>
						<Select.Trigger class="w-full rounded-lg bg-white dark:border-slate-700 dark:bg-slate-900">
							{cadenceLabel(cType)}
						</Select.Trigger>
						<Select.Content>
							{#each ['daily', 'weekly', 'monthly', 'milestone', 'streak'] as opt}
								<Select.Item value={opt} label={cadenceLabel(opt)}>{cadenceLabel(opt)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
				<div>
					<span class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300">
						{isBn ? 'টার্গেট অ্যাকশন' : 'Target Action'}
					</span>
					<Select.Root type="single" bind:value={cAction}>
						<Select.Trigger class="w-full rounded-lg bg-white dark:border-slate-700 dark:bg-slate-900">
							{actionLabel(cAction)}
						</Select.Trigger>
						<Select.Content>
							{#each ['orders', 'daily_checkin', 'referral', 'review'] as opt}
								<Select.Item value={opt} label={actionLabel(opt)}>{actionLabel(opt)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			</div>
			<div class="grid grid-cols-3 gap-3">
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-target">
						{isBn ? 'লক্ষ্য সংখ্যা' : 'Target Count'}
					</label>
					<input
						id="ch-target"
						type="number"
						min="1"
						bind:value={cTarget}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-reward">
						{isBn ? 'রিওয়ার্ড পয়েন্ট' : 'Reward Points'}
					</label>
					<input
						id="ch-reward"
						type="number"
						min="1"
						bind:value={cReward}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="ch-ends">
						{isBn ? 'মেয়াদ শেষ তারিখ' : 'Expiry Date'}
					</label>
					<input
						id="ch-ends"
						type="date"
						bind:value={cEndsAt}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
			</div>
			<label class="flex cursor-pointer items-center gap-2.5 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2.5 text-sm font-medium text-slate-700 dark:border-slate-800 dark:bg-slate-800/50 dark:text-slate-200">
				<input type="checkbox" bind:checked={cActive} class="h-4 w-4 rounded border-slate-300 text-primary focus:ring-primary" />
				{isBn ? 'চ্যালেঞ্জটি কাস্টমারদের জন্য সক্রিয় রাখুন' : 'Active & visible to customers'}
			</label>
		</div>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (chModalOpen = false)}>
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button onclick={saveChallenge} disabled={savingCh}>
				{#if savingCh}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{/if}
				{savingCh ? (isBn ? 'সেভ হচ্ছে...' : 'Saving...') : isBn ? 'সেভ করুন' : 'Save Challenge'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Manual Point Adjustment Modal -->
<Dialog.Root bind:open={adjustModalOpen}>
	<Dialog.Content class="max-w-md">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2">
				<SlidersHorizontal class="h-5 w-5 text-primary" />
				{isBn ? 'ম্যানুয়াল পয়েন্ট অ্যাডজাস্টমেন্ট' : 'Manual Point Adjustment'}
			</Dialog.Title>
		</Dialog.Header>
		{#if adjustTarget}
			<div class="space-y-4 py-2">
				<div class="rounded-xl border border-slate-200 bg-slate-50 p-3.5 dark:border-slate-800 dark:bg-slate-800/60">
					<p class="text-sm font-bold text-slate-900 dark:text-white">{adjustTarget.full_name}</p>
					<p class="text-xs text-slate-500 dark:text-slate-400">
						{adjustTarget.phone || adjustTarget.email || adjustTarget.user_id}
					</p>
					<div class="mt-2 flex items-center justify-between border-t border-slate-200/80 pt-2 text-xs dark:border-slate-700">
						<span class="text-slate-500 dark:text-slate-400">{isBn ? 'বর্তমান ব্যালেন্স' : 'Current Balance'}</span>
						<span class="font-bold text-slate-900 dark:text-white">{formatNumber(adjustTarget.available_points)} pts</span>
					</div>
				</div>

				<div class="grid grid-cols-2 gap-2">
					<button
						type="button"
						onclick={() => (adjustMode = 'credit')}
						class="flex items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-sm font-semibold transition {adjustMode === 'credit'
							? 'border-emerald-500 bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-300'
							: 'border-slate-200 text-slate-600 dark:border-slate-700 dark:text-slate-400'}"
					>
						<ArrowUpRight class="h-4 w-4" />
						{isBn ? 'পয়েন্ট যোগ (+)' : 'Credit (+)'}
					</button>
					<button
						type="button"
						onclick={() => (adjustMode = 'debit')}
						class="flex items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-sm font-semibold transition {adjustMode === 'debit'
							? 'border-rose-500 bg-rose-50 text-rose-700 dark:bg-rose-950/60 dark:text-rose-300'
							: 'border-slate-200 text-slate-600 dark:border-slate-700 dark:text-slate-400'}"
					>
						<ArrowDownRight class="h-4 w-4" />
						{isBn ? 'পয়েন্ট কাটুন (-)' : 'Debit (-)'}
					</button>
				</div>

				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="adj-pts">
						{isBn ? 'পয়েন্টের পরিমাণ *' : 'Points Amount *'}
					</label>
					<input
						id="adj-pts"
						type="number"
						min="1"
						max="1000000"
						bind:value={adjustPoints}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
					<p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
						{isBn ? 'অ্যাডজাস্টের পর ব্যালেন্স:' : 'Projected balance:'}
						<strong class="text-slate-900 dark:text-white">
							{formatNumber(
								adjustTarget.available_points +
									(adjustMode === 'credit' ? Number(adjustPoints) || 0 : -(Number(adjustPoints) || 0))
							)}
						</strong>
					</p>
				</div>

				<div>
					<label class="mb-1 block text-xs font-medium text-slate-700 dark:text-slate-300" for="adj-reason">
						{isBn ? 'কারণ (অডিট লগের জন্য আবশ্যক) *' : 'Reason (required for audit log) *'}
					</label>
					<input
						id="adj-reason"
						bind:value={adjustReason}
						placeholder={isBn ? 'যেমন: ডেলিভারি বিলম্বের ক্ষতিপূরণ বোনাস' : 'e.g. Service recovery bonus for delayed order'}
						class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 focus:border-primary focus:outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-white"
					/>
				</div>
			</div>
		{/if}
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (adjustModalOpen = false)}>
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button onclick={submitAdjustPoints} disabled={savingAdjust}>
				{#if savingAdjust}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{/if}
				{savingAdjust ? (isBn ? 'আপডেট হচ্ছে...' : 'Applying...') : isBn ? 'কনফার্ম করুন' : 'Apply Adjustment'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<!-- Delete Confirm Dialog -->
<Dialog.Root
	open={!!deleteTarget}
	onOpenChange={(o) => {
		if (!o) deleteTarget = null;
	}}
>
	<Dialog.Content class="max-w-sm">
		<Dialog.Header>
			<Dialog.Title class="flex items-center gap-2 text-red-600 dark:text-red-400">
				<AlertTriangle class="h-5 w-5" />
				{isBn ? 'মুছে ফেলার নিশ্চিতকরণ' : 'Confirm Delete'}
			</Dialog.Title>
		</Dialog.Header>
		<p class="text-sm text-slate-600 dark:text-slate-300">
			{#if isBn}
				আপনি কি নিশ্চিত যে <strong>{deleteTarget?.label}</strong> স্থায়ীভাবে মুছে ফেলতে চান?
			{:else}
				Are you sure you want to permanently delete <strong>{deleteTarget?.label}</strong>?
			{/if}
		</p>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (deleteTarget = null)}>
				{isBn ? 'বাতিল' : 'Cancel'}
			</Button>
			<Button variant="destructive" onclick={confirmDelete} disabled={deleting}>
				{#if deleting}
					<Loader2 class="mr-1.5 h-4 w-4 animate-spin" />
				{/if}
				{deleting ? (isBn ? 'মুছে ফেলা হচ্ছে...' : 'Deleting...') : isBn ? 'মুছে ফেলুন' : 'Delete'}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
