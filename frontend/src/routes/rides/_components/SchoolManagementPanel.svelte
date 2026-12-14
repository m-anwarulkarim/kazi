<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { auth } from '$lib/stores/auth.svelte';
	import { country } from '$lib/stores/country.svelte';
	import { getCountryPlaceholders } from '$lib/utils/country-placeholders';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import {
		School,
		ShieldCheck,
		KeyRound,
		CalendarCheck2,
		Ban,
		CheckCircle2,
		CreditCard,
		Plus,
		Phone,
		MapPin,
		Loader2,
		UserCheck,
		Clock
	} from 'lucide-svelte';

	interface SchoolItem {
		id: string;
		name: string;
		branch: string;
		city: string;
		address: string;
		gate_contact_name: string;
		gate_contact_phone: string;
		school_code: string;
		is_verified: boolean;
	}

	interface AttendanceLog {
		id: string;
		log_date: string;
		status: string;
		handover_pin: string;
		handover_by: string;
		notes: string;
	}

	interface TransportPass {
		id: string;
		plan_type: string;
		monthly_fee: number;
		currency: string;
		status: string;
		valid_until: string;
	}

	let {
		children = [],
		selectedChildId = $bindable(''),
		allowChildProfiles = true,
		onOpenAddChild
	}: {
		children: any[];
		selectedChildId?: string;
		allowChildProfiles?: boolean;
		onOpenAddChild?: () => void;
	} = $props();

	let isBn = $derived(i18n.locale === 'bn');

	let schools = $state<SchoolItem[]>([]);
	let loadingSchools = $state(true);
	let schoolSearch = $state('');

	let showAddSchool = $state(false);
	let newSchoolName = $state('');
	let newSchoolBranch = $state('');
	let newSchoolCity = $state(getCountryPlaceholders(country.code, country.current).city);
	let newGateName = $state('');
	let newGatePhone = $state('');
	let savingSchool = $state(false);

	let loadingOverview = $state(false);
	let todayLog = $state<AttendanceLog | null>(null);
	let history = $state<AttendanceLog[]>([]);
	let transportPass = $state<TransportPass | null>(null);
	let matchedSchool = $state<SchoolItem | null>(null);

	let busyAbsent = $state(false);
	let busyCheckin = $state(false);
	let busyPass = $state(false);

	const STATUS_LABELS: Record<string, { en: string; bn: string; cls: string }> = {
		scheduled: { en: 'Scheduled Today', bn: '', cls: 'bg-sky-500/15 text-sky-500 border-sky-500/30' },
		picked_up: { en: 'Picked Up (In Cab)', bn: '', cls: 'bg-amber-500/15 text-amber-500 border-amber-500/30' },
		arrived_school: { en: 'Safe at School Gate', bn: '', cls: 'bg-emerald-500/15 text-emerald-500 border-emerald-500/30' },
		departed_school: { en: 'Leaving School', bn: '', cls: 'bg-indigo-500/15 text-indigo-500 border-indigo-500/30' },
		dropped_home: { en: 'Dropped Safely Home', bn: '', cls: 'bg-emerald-500/15 text-emerald-500 border-emerald-500/30' },
		absent: { en: 'Marked Absent Today', bn: '', cls: 'bg-rose-500/15 text-rose-500 border-rose-500/30' }
	};

	let filteredSchools = $derived.by(() => {
		const q = schoolSearch.trim().toLowerCase();
		if (!q) return schools;
		return schools.filter(
			(s) =>
				s.name.toLowerCase().includes(q) ||
				s.branch.toLowerCase().includes(q) ||
				s.city.toLowerCase().includes(q) ||
				s.school_code.toLowerCase().includes(q)
		);
	});

	async function loadSchools() {
		loadingSchools = true;
		try {
			const res = await api.get<SchoolItem[]>('/kids/schools');
			if (res.success && Array.isArray(res.data)) {
				schools = res.data;
			}
		} catch {
			// non-blocking
		} finally {
			loadingSchools = false;
		}
	}

	async function loadOverview(cid: string) {
		if (!auth.isLoggedIn || !cid) return;
		loadingOverview = true;
		try {
			const res = await api.get<any>(`/kids/school-overview?child_id=${encodeURIComponent(cid)}`);
			if (res.success && res.data) {
				todayLog = res.data.today_attendance || null;
				history = Array.isArray(res.data.history) ? res.data.history : [];
				transportPass = res.data.transport_pass || null;
				matchedSchool = res.data.matched_school || null;
			}
		} catch {
			// non-blocking
		} finally {
			loadingOverview = false;
		}
	}

	onMount(() => {
		loadSchools();
	});

	$effect(() => {
		if (auth.isLoggedIn && selectedChildId) {
			loadOverview(selectedChildId);
		}
	});

	async function toggleAbsentToday() {
		if (!selectedChildId || !todayLog) return;
		busyAbsent = true;
		try {
			const nextAbsent = todayLog.status !== 'absent';
			const res = await api.post<AttendanceLog>('/kids/attendance/absent', {
				child_id: selectedChildId,
				absent: nextAbsent,
				notes: nextAbsent ? 'Parent marked absent — skip pickup' : 'Schedule resumed'
			});
			if (res.success && res.data) {
				todayLog = res.data;
				toast.success(
					nextAbsent
						? t('ui_marked_absent_driver_pickup_skipped_today')
						: t('ui_today_s_school_pickup_resumed')
				);
				loadOverview(selectedChildId);
			}
		} finally {
			busyAbsent = false;
		}
	}

	async function recordCheckin(status: string) {
		if (!selectedChildId) return;
		busyCheckin = true;
		try {
			const res = await api.post<AttendanceLog>('/kids/attendance/checkin', {
				child_id: selectedChildId,
				status,
				handover_by: matchedSchool?.gate_contact_name || 'Verified School Gate'
			});
			if (res.success && res.data) {
				todayLog = res.data;
				toast.success(t('ui_school_check_in_status_updated'));
				loadOverview(selectedChildId);
			}
		} finally {
			busyCheckin = false;
		}
	}

	async function activatePass(planType: 'weekly' | 'monthly' | 'term') {
		if (!selectedChildId) {
			toast.error(t('ui_select_a_child_profile_first'));
			return;
		}
		busyPass = true;
		try {
			const res = await api.post<TransportPass>('/kids/transport-pass', {
				child_id: selectedChildId,
				school_id: matchedSchool?.id || '',
				plan_type: planType,
				currency: 'BDT'
			});
			if (res.success && res.data) {
				transportPass = res.data;
				toast.success(t('ui_school_transport_pass_activated'));
			}
		} finally {
			busyPass = false;
		}
	}

	async function registerSchool() {
		if (!newSchoolName.trim()) {
			toast.error(t('ui_school_name_is_required'));
			return;
		}
		savingSchool = true;
		try {
			const res = await api.post<SchoolItem>('/kids/schools', {
				name: newSchoolName.trim(),
				branch: newSchoolBranch.trim(),
				city: newSchoolCity.trim() || getCountryPlaceholders(country.code, country.current).city,
				gate_contact_name: newGateName.trim(),
				gate_contact_phone: newGatePhone.trim()
			});
			if (res.success && res.data) {
				schools = [res.data, ...schools];
				showAddSchool = false;
				newSchoolName = '';
				newSchoolBranch = '';
				newGateName = '';
				newGatePhone = '';
				toast.success(t('ui_school_registered_successfully'));
			}
		} finally {
			savingSchool = false;
		}
	}
</script>

<Card class="rounded-3xl border-slate-200/80 dark:border-white/10 shadow-sm bg-white dark:bg-[#051811]">
	<CardContent class="p-4 sm:p-6 space-y-5">
		<!-- Header -->
		<div class="flex items-start justify-between gap-3 flex-wrap">
			<div>
				<h2 class="text-base sm:text-lg font-black text-slate-900 dark:text-white flex items-center gap-2">
					<School class="w-5 h-5 text-[#00EB79]" />
					{t('ui_school_management_transport_hub')}
				</h2>
				<p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">
					{t('ui_verified_schools_daily_gate_handover_pin_1')}
				</p>
			</div>

			{#if auth.isLoggedIn}
				<Button
					size="sm"
					variant="outline"
					onclick={() => (showAddSchool = !showAddSchool)}
					class="rounded-xl text-xs font-bold h-8 px-3 cursor-pointer"
				>
					<Plus class="w-3.5 h-3.5 mr-1" />
					{t('ui_register_school')}
				</Button>
			{/if}
		</div>

		<!-- Register School Form (Optional) -->
		{#if showAddSchool}
			<div class="rounded-2xl border border-[#00EB79]/30 bg-slate-50 dark:bg-white/5 p-3.5 space-y-2.5">
				<p class="text-xs font-bold text-slate-900 dark:text-white">
					{t('ui_register_a_new_school_madrasa')}
				</p>
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
					<input
						type="text"
						bind:value={newSchoolName}
						placeholder={t('ui_school_madrasa_name')}
						class="h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-xs"
					/>
					<input
						type="text"
						bind:value={newSchoolBranch}
						placeholder={t('ui_campus_branch')}
						class="h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-xs"
					/>
					<input
						type="text"
						bind:value={newGateName}
						placeholder={t('ui_gate_guard_teacher_name')}
						class="h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-xs"
					/>
					<input
						type="text"
						bind:value={newGatePhone}
						placeholder={t('ui_gate_contact_phone')}
						class="h-9 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-white dark:bg-slate-900 text-xs"
					/>
				</div>
				<div class="flex justify-end gap-2">
					<Button size="sm" variant="ghost" onclick={() => (showAddSchool = false)} class="h-8 text-xs cursor-pointer">
						{t('p4_cancel')}
					</Button>
					<Button
						size="sm"
						onclick={registerSchool}
						disabled={savingSchool}
						class="h-8 text-xs bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-bold cursor-pointer"
					>
						{savingSchool ? 'Saving...' : t('ui_save_school')}
					</Button>
				</div>
			</div>
		{/if}

		<!-- Child Selector + Live Daily Attendance & Transport Pass -->
		{#if !auth.isLoggedIn}
			<div class="rounded-2xl border border-dashed border-slate-300 dark:border-white/15 p-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-slate-50/70 dark:bg-white/[0.03]">
				<div class="space-y-0.5">
					<p class="text-xs font-bold text-slate-900 dark:text-white">
						{t('ui_sign_in_to_manage_daily_attendance_gate_pi')}
					</p>
					<p class="text-[11px] text-slate-500 dark:text-slate-400">
						{t('ui_you_can_browse_our_verified_partner_school')}
					</p>
				</div>
				<a href="/login" class="shrink-0">
					<Button size="sm" class="bg-[#00EB79] hover:bg-[#00d66c] text-[#04110D] font-bold rounded-xl text-xs cursor-pointer">
						{t('ui_sign_in_4')}
					</Button>
				</a>
			</div>
		{:else if children.length === 0}
			<div class="rounded-2xl border border-dashed border-slate-300 dark:border-white/15 p-5 text-center space-y-2.5">
				<p class="text-xs text-slate-500 dark:text-slate-400">
					{allowChildProfiles
						? t('ui_add_a_child_profile_first_to_activate_scho')
						: 'Child profile registration is currently disabled by administrator.'}
				</p>
				{#if allowChildProfiles && onOpenAddChild}
					<Button size="sm" onclick={onOpenAddChild} class="bg-[#00EB79] text-[#04110D] font-bold text-xs rounded-xl cursor-pointer">
						<Plus class="w-3.5 h-3.5 mr-1" />
						{t('ui_add_child_profile_3')}
					</Button>
				{/if}
			</div>
		{:else}
			<!-- Active Child Pills -->
			<div class="flex items-center gap-2 overflow-x-auto no-scrollbar pb-0.5">
				{#each children as c (c.id)}
					<button
						type="button"
						onclick={() => (selectedChildId = c.id)}
						class="px-3 py-1.5 rounded-full text-xs font-bold border transition-all whitespace-nowrap cursor-pointer {selectedChildId ===
						c.id
							? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
							: 'bg-slate-100 dark:bg-white/5 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/10'}"
					>
						{c.full_name} · {c.school_or_institution_name}
					</button>
				{/each}
			</div>

			{#if loadingOverview}
				<div class="py-6 text-center text-xs text-slate-400">
					<Loader2 class="w-5 h-5 animate-spin mx-auto text-[#00EB79]" />
				</div>
			{:else if todayLog}
				{@const st = STATUS_LABELS[todayLog.status] || STATUS_LABELS.scheduled}
				<!-- Today's Gate Handover & Absent Control -->
				<div class="rounded-2xl border border-slate-200 dark:border-white/10 bg-slate-50/70 dark:bg-white/[0.04] p-4 space-y-3">
					<div class="flex items-center justify-between gap-2 flex-wrap">
						<div class="flex items-center gap-2">
							<CalendarCheck2 class="w-4 h-4 text-[#00EB79]" />
							<span class="text-xs font-extrabold text-slate-900 dark:text-white">
								{t('ui_today_s_commute_status', { p0: todayLog.log_date })}
							</span>
						</div>
						<Badge class="border text-[10px] font-bold {st.cls}">
							{isBn ? st.bn : st.en}
						</Badge>
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
						<!-- 4-Digit Gate Handover PIN -->
						<div class="rounded-xl border border-[#00EB79]/30 bg-[#00EB79]/10 px-3.5 py-2.5 flex items-center justify-between">
							<div>
								<p class="text-[10px] font-bold uppercase tracking-wide text-emerald-700 dark:text-[#00EB79] flex items-center gap-1">
									<KeyRound class="w-3 h-3" />
									{t('ui_gate_handover_pin')}
								</p>
								<p class="text-[10px] text-slate-500 dark:text-slate-400">
									{t('ui_verified_by_driver_school_guard')}
								</p>
							</div>
							<span class="text-lg font-black tracking-widest text-slate-900 dark:text-white font-mono">
								{todayLog.handover_pin || '4829'}
							</span>
						</div>

						<!-- 1-Tap Mark Absent Today -->
						<div class="flex items-center gap-2">
							<Button
								size="sm"
								variant="outline"
								onclick={toggleAbsentToday}
								disabled={busyAbsent}
								class="flex-1 h-full min-h-[46px] rounded-xl text-xs font-bold cursor-pointer {todayLog.status ===
								'absent'
									? 'border-emerald-500/40 text-emerald-600 dark:text-emerald-400'
									: 'border-rose-500/40 text-rose-600 dark:text-rose-400 hover:bg-rose-500/10'}"
							>
								{#if todayLog.status === 'absent'}
									<CheckCircle2 class="w-3.5 h-3.5 mr-1.5" />
									{t('ui_resume_today_s_ride')}
								{:else}
									<Ban class="w-3.5 h-3.5 mr-1.5" />
									{t('ui_mark_absent_today')}
								{/if}
							</Button>
						</div>
					</div>

					<!-- Quick Gate Check-In Milestones -->
					{#if todayLog.status !== 'absent'}
						<div class="flex flex-wrap gap-1.5 pt-1">
							{#each [
								{ key: 'picked_up', bn: '', en: 'Picked Up' },
								{ key: 'arrived_school', bn: '', en: 'At School Gate' },
								{ key: 'dropped_home', bn: '', en: 'Dropped Home' }
							] as step (step.key)}
								<button
									type="button"
									disabled={busyCheckin}
									onclick={() => recordCheckin(step.key)}
									class="px-2.5 py-1 rounded-lg border text-[11px] font-semibold transition-colors cursor-pointer {todayLog.status ===
									step.key
										? 'bg-[#00EB79] text-[#04110D] border-[#00EB79]'
										: 'bg-white dark:bg-white/5 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/10 hover:border-[#00EB79]/50'}"
								>
									<UserCheck class="w-3 h-3 inline mr-1" />
									{isBn ? step.bn : step.en}
								</button>
							{/each}
						</div>
					{/if}
				</div>

				<!-- Monthly School Transport Pass -->
				<div class="rounded-2xl border border-slate-200 dark:border-white/10 p-4 space-y-3">
					<div class="flex items-center justify-between gap-2 flex-wrap">
						<h3 class="text-xs font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
							<CreditCard class="w-4 h-4 text-[#00EB79]" />
							{t('ui_school_transport_pass_billing')}
						</h3>
						{#if transportPass}
							<Badge class="bg-emerald-500/15 text-emerald-500 border-emerald-500/30 text-[10px] font-bold uppercase">
								{transportPass.plan_type} · {transportPass.status}
							</Badge>
						{/if}
					</div>

					<div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
						{#each [
							{ id: 'weekly', titleEn: 'Weekly Pass', titleBn: 'Weekly Pass', minor: 125000, subEn: '7 days · Round trip', subBn: '7 days · Round trip' },
							{ id: 'monthly', titleEn: 'Monthly Pass', titleBn: 'Monthly Pass', minor: 450000, subEn: '30 days · Priority driver', subBn: '30 days · Priority driver' },
							{ id: 'term', titleEn: 'Term Pass (3m)', titleBn: 'Term Pass (3m)', minor: 1200000, subEn: '90 days · Best savings', subBn: '90 days · Best savings' }
						] as plan (plan.id)}
							{@const isActive = transportPass?.plan_type === plan.id && transportPass?.status === 'active'}
							<button
								type="button"
								disabled={busyPass}
								onclick={() => activatePass(plan.id as 'weekly' | 'monthly' | 'term')}
								class="p-3 rounded-xl border text-left transition-all cursor-pointer {isActive
									? 'border-[#00EB79] bg-[#00EB79]/10'
									: 'border-slate-200 dark:border-white/10 bg-slate-50/50 dark:bg-white/[0.03] hover:border-[#00EB79]/50'}"
							>
								<p class="text-xs font-bold text-slate-900 dark:text-white">
									{isBn ? plan.titleBn : plan.titleEn}
								</p>
								<p class="text-sm font-black text-[#00EB79] mt-0.5">
									{i18n.formatMinorPrice(plan.minor, 'BDT')}
								</p>
								<p class="text-[10px] text-slate-500 dark:text-slate-400 mt-0.5">
									{isBn ? plan.subBn : plan.subEn}
								</p>
							</button>
						{/each}
					</div>
				</div>

				<!-- Recent Attendance History -->
				{#if history.length > 0}
					<div class="space-y-1.5">
						<p class="text-[11px] font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1">
							<Clock class="w-3 h-3" />
							{t('ui_recent_attendance_log')}
						</p>
						<div class="flex gap-2 overflow-x-auto no-scrollbar pb-1">
							{#each history.slice(0, 7) as h (h.id)}
								{@const hst = STATUS_LABELS[h.status] || STATUS_LABELS.scheduled}
								<div class="shrink-0 rounded-xl border border-slate-200 dark:border-white/10 px-2.5 py-1.5 bg-slate-50 dark:bg-white/5 text-[10px]">
									<p class="font-bold text-slate-700 dark:text-slate-200">{h.log_date}</p>
									<p class="font-semibold mt-0.5 {hst.cls} bg-transparent border-0 px-0">
										{isBn ? hst.bn : hst.en}
									</p>
								</div>
							{/each}
						</div>
					</div>
				{/if}
			{/if}
		{/if}

		<!-- Verified Partner Schools Directory -->
		<div class="space-y-2.5 pt-2 border-t border-slate-200/70 dark:border-white/10">
			<div class="flex items-center justify-between gap-2 flex-wrap">
				<h3 class="text-xs font-extrabold text-slate-900 dark:text-white flex items-center gap-1.5">
					<ShieldCheck class="w-4 h-4 text-[#00EB79]" />
					{t('ui_verified_schools_campuses', { p0: schools.length })}
				</h3>
				<input
					type="text"
					bind:value={schoolSearch}
					placeholder={t('ui_search_school_or_city')}
					class="h-8 px-3 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 text-xs w-full sm:w-52"
				/>
			</div>

			{#if loadingSchools}
				<div class="py-4 text-center text-xs text-slate-400">Loading...</div>
			{:else}
				<div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 max-h-56 overflow-y-auto pr-1">
					{#each filteredSchools as s (s.id)}
						<div class="rounded-xl border border-slate-200/80 dark:border-white/10 bg-slate-50/50 dark:bg-white/[0.03] p-3 space-y-1">
							<div class="flex items-start justify-between gap-2">
								<p class="text-xs font-bold text-slate-900 dark:text-white leading-snug">{s.name}</p>
								{#if s.is_verified}
									<Badge class="bg-emerald-500/15 text-emerald-500 border-emerald-500/30 text-[9px] shrink-0">
										Verified
									</Badge>
								{/if}
							</div>
							<p class="text-[11px] text-slate-500 dark:text-slate-400 flex items-center gap-1">
								<MapPin class="w-3 h-3 shrink-0 text-[#00EB79]" />
								<span class="truncate">{s.branch ? `${s.branch}, ` : ''}{s.city}</span>
							</p>
							{#if s.gate_contact_name}
								<p class="text-[10px] text-slate-500 dark:text-slate-400 flex items-center gap-1">
									<Phone class="w-2.5 h-2.5 shrink-0" />
									<span class="truncate">Gate: {s.gate_contact_name} ({s.gate_contact_phone})</span>
								</p>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</div>
	</CardContent>
</Card>
