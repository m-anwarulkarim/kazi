<script lang="ts">
	import { onMount } from 'svelte';
	import { i18n, t} from '$lib/i18n';

	let isBn = $derived(i18n.isBangla);
	import { api } from '$lib/api';
	import { Card, CardHeader, CardTitle, CardContent } from '$lib/components/ui/card/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { toast } from 'svelte-sonner';
	import {
		CloudRain,
		Sun,
		Snowflake,
		Sparkles,
		Bell,
		Search,
		Users,
		RefreshCw,
		Send,
		Power,
		Clock,
		Flame,
		CheckCircle2,
		Loader2,
		MapPin,
		Eye,
		Save,
		AlertCircle,
		SlidersHorizontal,
		Compass,
		Croissant,
		Coffee,
		UtensilsCrossed,
		CloudSun,
		Moon,
		Megaphone
	} from 'lucide-svelte';
	import GeoEventsPanel from './_components/GeoEventsPanel.svelte';
	import {
		showDesktopNotification,
		requestDesktopNotificationPermission,
		registerServiceWorker,
		getDesktopNotificationPermission
	} from '$lib/utils/desktop-notification';

	interface OverviewData {
		live_context: {
			enabled: boolean;
			quiet_hours: boolean;
			trigger: string;
			headline_bn?: string;
			weather?: {
				temperature_c: number;
				rain_mm: number;
				condition: string;
				emoji: string;
				summary_bn: string;
				summary_en: string;
				source: string;
			};
			meal?: {
				slot: string;
				label_bn: string;
				label_en: string;
				emoji: string;
				active_meal: boolean;
			};
		};
		config: {
			provider: string;
			timezone: string;
			max_per_day: number;
			cooldown_hours: number;
			quiet_start_hour: number;
			quiet_end_hour: number;
			check_interval_min: number;
			hot_temp_c: number;
			cold_temp_c: number;
			rain_threshold_mm: number;
		};
		stats: {
			profiles_count: number;
			opted_in_count: number;
			eligible_users_count?: number;
			searches_7d: number;
			events_7d: number;
			smart_notifs_today: number;
			smart_notifs_total: number;
			read_count?: number;
			read_rate_pct?: number;
		};
		top_searches: Array<{
			query_text: string;
			cuisine_tag: string;
			search_count: number;
			last_searched_at: string;
		}>;
		top_cuisines: Array<{
			cuisine: string;
			user_count: number;
		}>;
		recent_logs: Array<{
			id: string;
			user_name: string;
			user_phone: string;
			trigger_type: string;
			matched_food: string;
			weather_summary: string;
			title: string;
			body: string;
			is_read?: boolean;
			created_at: string;
		}>;
	}

	let BD_CITIES = $derived([
		{ key: 'dhaka', label: t('dhaka'), lat: 23.8103, lng: 90.4125 },
		{ key: 'chattogram', label: t('chattogram'), lat: 22.3569, lng: 91.7832 },
		{ key: 'sylhet', label: t('sylhet'), lat: 24.8949, lng: 91.8687 },
		{ key: 'rajshahi', label: t('rajshahi'), lat: 24.3745, lng: 88.6042 },
		{ key: 'khulna', label: t('khulna'), lat: 22.8456, lng: 89.5403 },
		{ key: 'rangpur', label: t('rangpur'), lat: 25.7439, lng: 89.2752 }
	]);

	let TRIGGER_PRESETS = $derived([
		{ key: 'rain', label: t('rain_77'), desc: t('khichuri_kacchi_and_favorite_food') },
		{ key: 'hot', label: t('hot_weather'), desc: t('chilled_drinks_juices_and_ice_cream') },
		{ key: 'cold', label: t('cold_weather'), desc: t('hot_soups_coffee_and_grilled_kebabs') },
		{ key: 'breakfast', label: t('breakfast'), desc: t('paratha_bakery_and_tea') },
		{ key: 'lunch', label: t('lunch'), desc: t('biryani_traditional_and_favorite_lunch') },
		{ key: 'snacks', label: t('evening_snacks'), desc: t('burgers_snacks_and_coffee') },
		{ key: 'dinner', label: t('dinner'), desc: t('kebabs_pizza_and_dinner_specials') }
	]);

	let LOG_FILTER_OPTIONS = $derived([
		{ key: 'all', label: t('ref_tab_all'), icon: null },
		{ key: 'rain', label: 'Rain', icon: CloudRain },
		{ key: 'hot', label: 'Hot', icon: Sun },
		{ key: 'cold', label: 'Cold', icon: Snowflake },
		{ key: 'breakfast', label: 'Breakfast', icon: Croissant },
		{ key: 'lunch', label: 'Lunch', icon: UtensilsCrossed },
		{ key: 'snacks', label: 'Snacks', icon: Coffee },
		{ key: 'dinner', label: 'Dinner', icon: UtensilsCrossed }
	]);

	let loading = $state(true);
	let refreshingWeather = $state(false);
	let toggling = $state(false);
	let simulating = $state(false);
	let savingConfig = $state(false);
	let data = $state<OverviewData | null>(null);

	let selectedCityKey = $state<string>('dhaka');
	let selectedCity = $derived(BD_CITIES.find((c) => c.key === selectedCityKey) ?? BD_CITIES[0]);

	let simTrigger = $state('rain');
	let simScope = $state<'self' | 'all'>('self');
	let lastPreview = $state<{
		title?: string;
		body?: string;
		matched_food?: string;
		link_url?: string;
		sent_count?: number;
		users_evaluated?: number;
	} | null>(null);

	let cfgForm = $state({
		rain_threshold_mm: 0.5,
		hot_temp_c: 33,
		cold_temp_c: 18,
		max_per_day: 2,
		cooldown_hours: 4,
		quiet_start_hour: 23,
		quiet_end_hour: 7
	});

	let logFilter = $state<string>('all');
	let logSearch = $state('');

	type ActiveSection = 'weather_meal' | 'geo_events';
	let activeSection = $state<ActiveSection>('weather_meal');

	let eligibleUsersCount = $derived(
		data ? (data.stats.eligible_users_count ?? data.stats.opted_in_count) : 0
	);

	let filteredLogs = $derived.by(() => {
		const logs = data?.recent_logs ?? [];
		const q = logSearch.trim().toLowerCase();
		return logs.filter((log) => {
			if (logFilter !== 'all' && log.trigger_type?.toLowerCase() !== logFilter) {
				return false;
			}
			if (!q) return true;
			return (
				(log.user_name ?? '').toLowerCase().includes(q) ||
				(log.user_phone ?? '').toLowerCase().includes(q) ||
				(log.matched_food ?? '').toLowerCase().includes(q) ||
				(log.title ?? '').toLowerCase().includes(q)
			);
		});
	});

	function syncConfigForm(cfg: OverviewData['config']) {
		cfgForm = {
			rain_threshold_mm: Number(cfg.rain_threshold_mm ?? 0.5),
			hot_temp_c: Number(cfg.hot_temp_c ?? 33),
			cold_temp_c: Number(cfg.cold_temp_c ?? 18),
			max_per_day: Number(cfg.max_per_day ?? 2),
			cooldown_hours: Number(cfg.cooldown_hours ?? 4),
			quiet_start_hour: Number(cfg.quiet_start_hour ?? 23),
			quiet_end_hour: Number(cfg.quiet_end_hour ?? 7)
		};
	}

	async function loadOverview(silent = false, forceRefresh = false) {
		if (!silent) loading = true;
		if (forceRefresh) refreshingWeather = true;
		try {
			const params = new URLSearchParams({
				lat: String(selectedCity.lat),
				lng: String(selectedCity.lng)
			});
			if (forceRefresh) params.set('force_refresh', 'true');
			const res = await api.get<OverviewData>(`/admin/smart-triggers/overview?${params.toString()}`);
			if (res.success && res.data) {
				data = res.data;
				syncConfigForm(res.data.config);
				if (forceRefresh) {
					toast.success(isBn ? `${selectedCity.label}-এর লাইভ আবহাওয়া আপডেট হয়েছে` : `Live weather updated for ${selectedCity.label}`);
				}
			} else {
				toast.error(res.error || (t('failed_to_load_smart_trigger_data')));
			}
		} catch {
			toast.error(t('server_connection_lost'));
		} finally {
			loading = false;
			refreshingWeather = false;
		}
	}

	async function selectCity(cityKey: string) {
		if (cityKey === selectedCityKey) return;
		selectedCityKey = cityKey;
		await loadOverview(false, false);
	}

	async function saveConfig() {
		savingConfig = true;
		try {
			const payload = {
				max_per_day: Number(cfgForm.max_per_day),
				cooldown_hours: Number(cfgForm.cooldown_hours),
				quiet_start_hour: Number(cfgForm.quiet_start_hour),
				quiet_end_hour: Number(cfgForm.quiet_end_hour),
				hot_temp_c: Number(cfgForm.hot_temp_c),
				cold_temp_c: Number(cfgForm.cold_temp_c),
				rain_threshold_mm: Number(cfgForm.rain_threshold_mm)
			};
			const res = await api.put<OverviewData['config']>('/admin/smart-triggers/config', payload);
			if (res.success) {
				toast.success(res.message || (t('settings_saved_successfully')));
				await loadOverview(true);
			} else {
				toast.error(res.error || (t('failed_to_save_settings')));
			}
		} catch {
			toast.error(t('server_connection_lost'));
		} finally {
			savingConfig = false;
		}
	}

	async function toggleMasterSwitch() {
		if (!data) return;
		toggling = true;
		const nextEnabled = !data.live_context.enabled;
		try {
			const res = await api.put('/admin/smart-triggers/toggle', { enabled: nextEnabled });
			if (res.success) {
				toast.success(res.message || (nextEnabled ? (t('engine_enabled')) : (t('engine_disabled'))));
				await loadOverview(true);
			} else {
				toast.error(res.error || (t('update_failed')));
			}
		} finally {
			toggling = false;
		}
	}

	let desktopPermission = $state<NotificationPermission | 'unsupported'>('default');
	let testingDesktop = $state(false);

	function updatePermissionState() {
		desktopPermission = getDesktopNotificationPermission();
	}

	async function testDesktopNotification() {
		testingDesktop = true;
		try {
			const perm = await requestDesktopNotificationPermission();
			desktopPermission = perm;
			if (perm === 'granted') {
				const ok = await showDesktopNotification(t('kazi_superapp_test_notification'), {
					body: t('desktop_notification_is_working_properly'),
					linkUrl: '/admin/smart-triggers'
				});
				if (ok) {
					toast.success(t('desktop_notification_sent_to_screen'));
				} else {
					toast.error(t('could_not_send_desktop_notification_check_browser'));
				}
			} else {
				toast.error(t('notification_permission_not_granted_please_allow_n'));
			}
		} finally {
			testingDesktop = false;
		}
	}

	async function runSimulation() {
		simulating = true;
		lastPreview = null;
		try {
			const res = await api.post<any>('/admin/smart-triggers/simulate', {
				trigger: simTrigger,
				scope: simScope
			});
			if (res.success && res.data) {
				lastPreview = res.data;
				toast.success(res.message || (t('trigger_executed_successfully')));

				// Deliver Real Native OS Desktop Notification (Windows Action Center banner)
				const notifTitle = res.data.title || 'KAZI Smart Trigger Alert';
				const notifBody = res.data.body || '';
				const notifLink = res.data.link_url || '/food';
				await showDesktopNotification(notifTitle, {
					body: notifBody,
					tag: res.data.notification_id || `sim-${Date.now()}`,
					linkUrl: notifLink
				});

				await loadOverview(true);
			} else {
				toast.error(res.error || (t('failed_to_run_trigger')));
			}
		} finally {
			simulating = false;
		}
	}

	function triggerBadgeClass(triggerKey: string): string {
		switch (triggerKey) {
			case 'rain':
				return 'bg-sky-50 text-sky-700 border-sky-200';
			case 'hot':
				return 'bg-amber-50 text-amber-700 border-amber-200';
			case 'cold':
				return 'bg-indigo-50 text-indigo-700 border-indigo-200';
			case 'lunch':
			case 'dinner':
				return 'bg-emerald-50 text-emerald-700 border-emerald-200';
			default:
				return 'bg-violet-50 text-violet-700 border-violet-200';
		}
	}

	onMount(() => {
		loadOverview();
		updatePermissionState();
		registerServiceWorker();
	});
</script>

<svelte:head>
	<title>{t('smart_triggers_weather_control')} | KAZI Admin</title>
</svelte:head>

<div class="space-y-6 pb-10">
	<!-- Top Page Header -->
	<div class="flex flex-wrap items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-black text-slate-900 flex items-center gap-2.5">
				<CloudRain class="w-7 h-7 text-[#5B4DFF]" />
				<span>{t('smart_personalization_weather_triggers')}</span>
			</h1>
			<p class="text-xs text-slate-500 mt-1">
				{t('control_automated_notifications_based_on_live_weat')}
			</p>
		</div>

		<div class="flex items-center gap-2.5">
			<Button
				variant="outline"
				size="sm"
				onclick={testDesktopNotification}
				disabled={testingDesktop}
				class="rounded-xl text-xs font-bold cursor-pointer gap-1.5 border-indigo-200 text-indigo-700 hover:bg-indigo-50"
			>
				<Bell class="w-3.5 h-3.5 {testingDesktop ? 'animate-bounce' : ''}" />
				<span>{t('test_desktop_alert')}</span>
			</Button>

			<Button
				variant="outline"
				size="sm"
				onclick={() => loadOverview(false)}
				disabled={loading}
				class="rounded-xl text-xs font-bold cursor-pointer gap-1.5"
			>
				<RefreshCw class="w-3.5 h-3.5 {loading ? 'animate-spin' : ''}" />
				<span>{t('refresh')}</span>
			</Button>

			{#if data}
				<Button
					size="sm"
					onclick={toggleMasterSwitch}
					disabled={toggling}
					class="rounded-xl text-xs font-black cursor-pointer gap-1.5 {data.live_context.enabled
						? 'bg-emerald-600 hover:bg-emerald-700 text-white'
						: 'bg-rose-600 hover:bg-rose-700 text-white'}"
				>
					<Power class="w-3.5 h-3.5" />
					<span>
						{toggling
							? (t('minv_btn_updating'))
							: data.live_context.enabled
								? (t('engine_on'))
								: (t('engine_off'))}
					</span>
				</Button>
			{/if}
		</div>
	</div>

	<!-- Main Mode Tabs -->
	<div class="flex items-center gap-2 p-1 bg-slate-100 rounded-2xl w-fit border border-slate-200/80 shadow-xs">
		<button
			type="button"
			onclick={() => (activeSection = 'weather_meal')}
			class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-black transition-all cursor-pointer {activeSection === 'weather_meal'
				? 'bg-white text-slate-900 shadow-sm'
				: 'text-slate-600 hover:text-slate-900'}"
		>
			<CloudRain class="w-4 h-4 text-[#5B4DFF]" />
			<span>{t('weather_meal_triggers')}</span>
		</button>

		<button
			type="button"
			onclick={() => (activeSection = 'geo_events')}
			class="flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-black transition-all cursor-pointer {activeSection === 'geo_events'
				? 'bg-[#5B4DFF] text-white shadow-sm'
				: 'text-slate-600 hover:text-slate-900'}"
		>
			<Compass class="w-4 h-4 {activeSection === 'geo_events' ? 'text-white' : 'text-[#5B4DFF]'}" />
			<span>{t('geoevents_crowd_hotspots')}</span>
			<span class="px-1.5 py-0.5 rounded-full text-[10px] font-extrabold {activeSection === 'geo_events' ? 'bg-white/20 text-white' : 'bg-rose-500 text-white animate-pulse'}">NEW</span>
		</button>
	</div>

	{#if activeSection === 'geo_events'}
		<GeoEventsPanel />
	{:else}
	{#if loading && !data}
		<div class="p-16 text-center text-slate-400 text-sm flex items-center justify-center gap-2">
			<Loader2 class="w-5 h-5 animate-spin text-[#5B4DFF]" />
			<span>{t('loading_live_weather_and_personalization_data')}</span>
		</div>
	{:else if data}
		<!-- 1. Live Weather & Meal Context Banner -->
		<Card class="rounded-2xl border-slate-200/80 bg-gradient-to-r from-[#061813] via-[#0a2920] to-[#0d3528] text-white shadow-md">
			<CardContent class="p-5 sm:p-6 space-y-4">
				<!-- Bangladesh City Weather Selector & Force Refresh Bar -->
				<div class="flex flex-wrap items-center justify-between gap-2.5 pb-3.5 border-b border-white/10">
					<div class="flex items-center gap-1.5 flex-wrap">
						<span class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-200/90 mr-1">
							<MapPin class="w-3.5 h-3.5 text-[#00EB79]" />
							<span>{t('city')}</span>
						</span>
						{#each BD_CITIES as city}
							<button
								type="button"
								onclick={() => selectCity(city.key)}
								disabled={loading}
								class="px-2.5 py-1 rounded-lg text-[11px] font-bold transition-all cursor-pointer border {selectedCityKey === city.key
									? 'bg-[#00EB79] text-[#04110D] border-[#00EB79] shadow-xs'
									: 'bg-white/10 text-white/85 border-white/15 hover:bg-white/20'}"
							>
								{city.label}
							</button>
						{/each}
					</div>

					<button
						type="button"
						onclick={() => loadOverview(false, true)}
						disabled={loading || refreshingWeather}
						class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/20 border border-white/20 text-[11px] font-bold text-white transition-all cursor-pointer disabled:opacity-60"
					>
						<RefreshCw class="w-3.5 h-3.5 {refreshingWeather || loading ? 'animate-spin' : ''}" />
						<span>{t('refresh_weather')}</span>
					</button>
				</div>

				<div class="flex flex-col lg:flex-row lg:items-center justify-between gap-4">
					<div class="flex items-center gap-4">
						<div class="w-14 h-14 rounded-2xl bg-white/10 border border-white/15 flex items-center justify-center shrink-0">
							{#if (data.live_context.weather?.rain_mm ?? 0) > 0 || data.live_context.trigger === 'rain'}
								<CloudRain class="w-7 h-7 text-sky-300" />
							{:else if (data.live_context.weather?.temperature_c ?? 25) >= (data.config?.hot_temp_c ?? 33) || data.live_context.trigger === 'hot'}
								<Sun class="w-7 h-7 text-amber-300" />
							{:else if (data.live_context.weather?.temperature_c ?? 25) <= (data.config?.cold_temp_c ?? 18) || data.live_context.trigger === 'cold'}
								<Snowflake class="w-7 h-7 text-cyan-200" />
							{:else}
								<CloudSun class="w-7 h-7 text-amber-200" />
							{/if}
						</div>
						<div>
							<div class="flex items-center gap-2 flex-wrap">
								<Badge class="bg-[#00EB79]/20 text-[#00EB79] border-[#00EB79]/40 text-[10px] font-black uppercase">
									LIVE {data.live_context.weather?.source || 'open-meteo'} · {selectedCity.label}
								</Badge>
								<Badge class="bg-white/10 text-white border-white/20 text-[10px] font-bold inline-flex items-center gap-1">
									{#if data.live_context.meal?.slot === 'breakfast'}
										<Croissant class="w-3 h-3" />
									{:else if data.live_context.meal?.slot === 'snacks'}
										<Coffee class="w-3 h-3" />
									{:else}
										<UtensilsCrossed class="w-3 h-3" />
									{/if}
									<span>{data.live_context.meal?.label_bn}</span>
								</Badge>
								{#if data.live_context.quiet_hours}
									<Badge class="bg-amber-500/20 text-amber-300 border-amber-400/40 text-[10px] font-bold inline-flex items-center gap-1">
										<Moon class="w-3 h-3" />
										<span>Quiet Hours Active</span>
									</Badge>
								{/if}
							</div>
							<h2 class="text-lg sm:text-xl font-black mt-1.5">
								{isBn ? (data.live_context.weather?.summary_bn || `${selectedCity.label}-এর লাইভ আবহাওয়া`) : (data.live_context.weather?.summary_en || `Live weather for ${selectedCity.label}`)}
							</h2>
							<p class="text-xs text-emerald-100/80 mt-0.5">
								{isBn ? (data.live_context.headline_bn || 'স্বয়ংক্রিয় স্মার্ট নোটিফিকেশন ইঞ্জিন প্রস্তুত') : 'Automated smart notification engine ready'}
							</p>
						</div>
					</div>

					<div class="grid grid-cols-3 gap-3 shrink-0 text-center">
						<div class="px-3.5 py-2 rounded-xl bg-white/10 border border-white/10">
							<div class="text-lg font-black text-[#00EB79] font-mono">
								{data.live_context.weather?.temperature_c ?? '--'}°C
							</div>
							<div class="text-[10px] text-white/70 font-semibold">{t('temperature')}</div>
						</div>
						<div class="px-3.5 py-2 rounded-xl bg-white/10 border border-white/10">
							<div class="text-lg font-black text-sky-300 font-mono">
								{data.live_context.weather?.rain_mm ?? 0} mm
							</div>
							<div class="text-[10px] text-white/70 font-semibold">{t('rainfall')}</div>
						</div>
						<div class="px-3.5 py-2 rounded-xl bg-white/10 border border-white/10">
							<div class="text-lg font-black text-amber-300 font-mono">
								{data.config.check_interval_min}m
							</div>
							<div class="text-[10px] text-white/70 font-semibold">{t('check_cycle')}</div>
						</div>
					</div>
				</div>
			</CardContent>
		</Card>

		<!-- 2. 4 KPI Cards -->
		<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardContent class="p-4 flex items-center justify-between">
					<div>
						<p class="text-xs font-bold text-slate-500">{t('reachable_users_eligible')}</p>
						<p class="text-2xl font-black text-slate-900 mt-1">{eligibleUsersCount}</p>
						<p class="text-[11px] text-emerald-600 font-semibold mt-0.5">
							{t('profiles')}{data.stats.profiles_count} · {isBn ? `অপ্ট-ইন: ${data.stats.opted_in_count} জন` : `Opted In: ${data.stats.opted_in_count}`}
						</p>
					</div>
					<div class="w-11 h-11 rounded-2xl bg-violet-50 text-[#5B4DFF] flex items-center justify-center">
						<Users class="w-5 h-5" />
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardContent class="p-4 flex items-center justify-between">
					<div>
						<p class="text-xs font-bold text-slate-500">{t('7day_food_searches')}</p>
						<p class="text-2xl font-black text-slate-900 mt-1">{data.stats.searches_7d}</p>
						<p class="text-[11px] text-slate-500 mt-0.5">{isBn ? `মোট সিগন্যাল: ${data.stats.events_7d}` : `Total Signals: ${data.stats.events_7d}`}</p>
					</div>
					<div class="w-11 h-11 rounded-2xl bg-sky-50 text-sky-600 flex items-center justify-center">
						<Search class="w-5 h-5" />
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardContent class="p-4 flex items-center justify-between">
					<div>
						<p class="text-xs font-bold text-slate-500">{t('todays_smart_alerts')}</p>
						<p class="text-2xl font-black text-emerald-600 mt-1">{data.stats.smart_notifs_today}</p>
						<p class="text-[11px] text-slate-500 mt-0.5">{isBn ? `সর্বমোট: ${data.stats.smart_notifs_total}` : `Total Sent: ${data.stats.smart_notifs_total}`}</p>
					</div>
					<div class="w-11 h-11 rounded-2xl bg-emerald-50 text-emerald-600 flex items-center justify-center">
						<Bell class="w-5 h-5" />
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardContent class="p-4 flex items-center justify-between">
					<div>
						<p class="text-xs font-bold text-slate-500">{t('notification_read_rate')}</p>
						<p class="text-2xl font-black text-slate-900 mt-1">
							{Math.round((data.stats.read_rate_pct ?? 0) * 10) / 10}%
						</p>
						<p class="text-[11px] text-emerald-600 font-semibold mt-0.5">
							{data.stats.read_count ?? 0}/{data.stats.smart_notifs_total} {t('read')}
						</p>
					</div>
					<div class="w-11 h-11 rounded-2xl bg-amber-50 text-amber-600 flex items-center justify-center">
						<Eye class="w-5 h-5" />
					</div>
				</CardContent>
			</Card>
		</div>

		<!-- 3. Live Trigger Simulator Card -->
		<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
			<CardHeader class="pb-3 border-b border-slate-100">
				<div class="flex flex-wrap items-center justify-between gap-2">
					<CardTitle class="text-base font-black text-slate-900 flex items-center gap-2">
						<Sparkles class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('live_weather_timing_trigger_simulator')}</span>
					</CardTitle>
					<div>
						{#if desktopPermission === 'granted'}
							<span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-emerald-50 text-emerald-700 border border-emerald-200">
								<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
								{t('desktop_notifications_active')}
							</span>
						{:else}
							<button
								type="button"
								onclick={testDesktopNotification}
								class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold bg-amber-50 text-amber-800 border border-amber-200 hover:bg-amber-100 cursor-pointer"
							>
								<Bell class="w-3 h-3 text-amber-600" />
								{t('enable_desktop_notifications')}
							</button>
						{/if}
					</div>
				</div>
				<p class="text-xs text-slate-500">
					{t('simulate_any_weather_or_meal_timing_trigger_to_tes')}
				</p>
			</CardHeader>
			<CardContent class="p-5 space-y-4">
				<div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-7 gap-2">
					{#each TRIGGER_PRESETS as preset}
						<button
							type="button"
							onclick={() => (simTrigger = preset.key)}
							class="p-2.5 rounded-xl border text-left transition-all cursor-pointer {simTrigger === preset.key
								? 'bg-[#5B4DFF]/10 border-[#5B4DFF] text-[#5B4DFF] shadow-2xs'
								: 'bg-slate-50 border-slate-200 text-slate-700 hover:border-slate-300'}"
						>
							<div class="text-xs font-extrabold">{preset.label}</div>
							<div class="text-[10px] text-slate-500 mt-0.5 line-clamp-2">{preset.desc}</div>
						</button>
					{/each}
				</div>

				<div class="flex flex-wrap items-center justify-between gap-3 pt-1">
					<div class="flex items-center gap-2">
						<button
							type="button"
							onclick={() => (simScope = 'self')}
							class="px-3.5 py-2 rounded-xl text-xs font-bold border cursor-pointer {simScope === 'self'
								? 'bg-emerald-50 border-emerald-500 text-emerald-700'
								: 'bg-white border-slate-200 text-slate-600'}"
						>
							{t('test_on_my_account_only_safe')}
						</button>
						<button
							type="button"
							onclick={() => (simScope = 'all')}
							class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl text-xs font-bold border cursor-pointer {simScope === 'all'
								? 'bg-amber-50 border-amber-500 text-amber-800'
								: 'bg-white border-slate-200 text-slate-600'}"
						>
							<Megaphone class="w-3.5 h-3.5 shrink-0" />
							<span>{isBn ? `সব রিচেবল ইউজারে পাঠান (${eligibleUsersCount} জন)` : `Broadcast to all reachable users (${eligibleUsersCount})`}</span>
						</button>
					</div>

					<Button
						onclick={runSimulation}
						disabled={simulating}
						class="rounded-xl bg-[#5B4DFF] hover:bg-[#493ae6] text-white text-xs font-black px-5 h-10 cursor-pointer gap-2"
					>
						{#if simulating}
							<Loader2 class="w-4 h-4 animate-spin" />
							<span>{t('sending')}</span>
						{:else}
							<Send class="w-4 h-4" />
							<span>{t('run_smart_trigger')}</span>
						{/if}
					</Button>
				</div>

				{#if lastPreview}
					<div class="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 space-y-2">
						<div class="flex items-center justify-between gap-2 flex-wrap">
							<div class="flex items-center gap-1.5 text-xs font-black text-emerald-700">
								<CheckCircle2 class="w-4 h-4" />
								{#if typeof lastPreview.sent_count === 'number'}
									<span>
										{isBn ? `ব্রডকাস্ট সম্পন্ন! মূল্যায়ন: ${lastPreview.users_evaluated} জন · পাঠানো হয়েছে: ${lastPreview.sent_count} জন` : `Broadcast completed! Evaluated: ${lastPreview.users_evaluated} · Sent: ${lastPreview.sent_count}`}
									</span>
								{:else}
									<span>{isBn ? `লাইভ নোটিফিকেশন ডেলিভার্ড! (ম্যাচড খাবার: ${lastPreview.matched_food})` : `Live notification delivered! (Matched: ${lastPreview.matched_food})`}</span>
								{/if}
							</div>
							{#if lastPreview.title}
								<button
									type="button"
									onclick={() => {
										showDesktopNotification(lastPreview?.title || '', {
											body: lastPreview?.body || '',
											linkUrl: lastPreview?.link_url || '/food'
										});
									}}
									class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-800 hover:text-emerald-950 underline cursor-pointer"
								>
									<Bell class="w-3 h-3" />
									{t('view_again_in_banner')}
								</button>
							{/if}
						</div>
						{#if lastPreview.title}
							<p class="text-sm font-black text-slate-900">{lastPreview.title}</p>
							<p class="text-xs text-slate-600">{lastPreview.body}</p>
						{/if}
					</div>
				{/if}
			</CardContent>
		</Card>

		<!-- 4. 2-Column Insights: Top Searches & Taste Distribution + Rules -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
			<!-- Top Search Intents -->
			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
						<Flame class="w-4 h-4 text-rose-500" />
						<span>{t('top_customer_food_search_intents')}</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-4">
					{#if data.top_searches.length === 0}
						<p class="text-xs text-slate-400 text-center py-6">{t('no_customer_search_signals_recorded_yet')}</p>
					{:else}
						<div class="space-y-2.5">
							{#each data.top_searches as item, idx}
								{@const maxCnt = Math.max(1, Number(data.top_searches[0]?.search_count || 1))}
								{@const pct = Math.min(100, Math.round((Number(item.search_count) / maxCnt) * 100))}
								<div class="space-y-1">
									<div class="flex items-center justify-between text-xs">
										<div class="flex items-center gap-2">
											<span class="w-5 h-5 rounded-md bg-slate-100 text-slate-600 font-black text-[10px] flex items-center justify-center">
												{idx + 1}
											</span>
											<span class="font-bold text-slate-900">{item.query_text}</span>
											{#if item.cuisine_tag}
												<Badge class="text-[10px] bg-emerald-50 text-emerald-700 border-emerald-200">
													{item.cuisine_tag}
												</Badge>
											{/if}
										</div>
										<span class="font-mono font-black text-[#5B4DFF]">{item.search_count}x</span>
									</div>
									<div class="h-1.5 rounded-full bg-slate-100 overflow-hidden">
										<div class="h-full rounded-full bg-[#5B4DFF]" style="width: {pct}%"></div>
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</CardContent>
			</Card>

			<!-- Taste Preferences & Live Editable Thresholds / Anti-Spam Form -->
			<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs">
				<CardHeader class="pb-3 border-b border-slate-100">
					<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
						<SlidersHorizontal class="w-4 h-4 text-[#5B4DFF]" />
						<span>{t('category_preferences_antispam_thresholds')}</span>
					</CardTitle>
				</CardHeader>
				<CardContent class="p-4 space-y-4">
					{#if data.top_cuisines.length > 0}
						<div class="flex flex-wrap gap-2">
							{#each data.top_cuisines as c}
								<span class="px-3 py-1.5 rounded-full bg-violet-50 border border-violet-200 text-xs font-bold text-violet-800">
									{c.cuisine} · <b class="font-mono">{c.user_count}</b> {t('users_78')}
								</span>
							{/each}
						</div>
					{:else}
						<p class="text-xs text-slate-400">{t('user_preference_test_chips_will_appear_here')}</p>
					{/if}

					<form
						onsubmit={(e) => {
							e.preventDefault();
							saveConfig();
						}}
						class="space-y-3.5 pt-3 border-t border-slate-100"
					>
						<div>
							<p class="text-[11px] font-extrabold text-slate-600 uppercase tracking-wide mb-2">
								{t('weather_trigger_thresholds')}
							</p>
							<div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
								<label class="p-2.5 rounded-xl bg-sky-50/70 border border-sky-200/80 space-y-1 block">
									<span class="flex items-center gap-1 text-[11px] font-bold text-sky-800">
										<CloudRain class="w-3.5 h-3.5 text-sky-600" />
										<span>{t('rain_mm')}</span>
									</span>
									<input
										type="number"
										step="0.1"
										min="0"
										bind:value={cfgForm.rain_threshold_mm}
										class="w-full rounded-lg border border-sky-200 bg-white px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-sky-400"
									/>
								</label>

								<label class="p-2.5 rounded-xl bg-amber-50/70 border border-amber-200/80 space-y-1 block">
									<span class="flex items-center gap-1 text-[11px] font-bold text-amber-800">
										<Sun class="w-3.5 h-3.5 text-amber-600" />
										<span>{t('hot_c')}</span>
									</span>
									<input
										type="number"
										step="0.5"
										bind:value={cfgForm.hot_temp_c}
										class="w-full rounded-lg border border-amber-200 bg-white px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-amber-400"
									/>
								</label>

								<label class="p-2.5 rounded-xl bg-indigo-50/70 border border-indigo-200/80 space-y-1 block">
									<span class="flex items-center gap-1 text-[11px] font-bold text-indigo-800">
										<Snowflake class="w-3.5 h-3.5 text-indigo-600" />
										<span>{t('cold_c')}</span>
									</span>
									<input
										type="number"
										step="0.5"
										bind:value={cfgForm.cold_temp_c}
										class="w-full rounded-lg border border-indigo-200 bg-white px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-indigo-400"
									/>
								</label>
							</div>
						</div>

						<div>
							<p class="text-[11px] font-extrabold text-slate-600 uppercase tracking-wide mb-2">
								{t('antispam_quiet_hours')}
							</p>
							<div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
								<label class="space-y-1 block">
									<span class="text-[11px] font-bold text-slate-600">{t('max_day')}</span>
									<input
										type="number"
										min="1"
										max="20"
										bind:value={cfgForm.max_per_day}
										class="w-full rounded-lg border border-slate-200 bg-slate-50/60 px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
									/>
								</label>

								<label class="space-y-1 block">
									<span class="text-[11px] font-bold text-slate-600">{t('cooldown_hr')}</span>
									<input
										type="number"
										min="0"
										max="48"
										bind:value={cfgForm.cooldown_hours}
										class="w-full rounded-lg border border-slate-200 bg-slate-50/60 px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
									/>
								</label>

								<label class="space-y-1 block">
									<span class="text-[11px] font-bold text-slate-600">{t('quiet_start_h')}</span>
									<input
										type="number"
										min="0"
										max="23"
										bind:value={cfgForm.quiet_start_hour}
										class="w-full rounded-lg border border-slate-200 bg-slate-50/60 px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
									/>
								</label>

								<label class="space-y-1 block">
									<span class="text-[11px] font-bold text-slate-600">{t('quiet_end_h')}</span>
									<input
										type="number"
										min="0"
										max="23"
										bind:value={cfgForm.quiet_end_hour}
										class="w-full rounded-lg border border-slate-200 bg-slate-50/60 px-2.5 py-1.5 text-xs font-mono font-bold text-slate-900 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]"
									/>
								</label>
							</div>
						</div>

						<div class="flex justify-end pt-1">
							<Button
								type="submit"
								disabled={savingConfig}
								size="sm"
								class="rounded-xl bg-[#5B4DFF] hover:bg-[#493ae6] text-white text-xs font-black px-4 h-9 cursor-pointer gap-1.5"
							>
								{#if savingConfig}
									<Loader2 class="w-3.5 h-3.5 animate-spin" />
									<span>{t('saving')}</span>
								{:else}
									<Save class="w-3.5 h-3.5" />
									<span>{t('save_settings')}</span>
								{/if}
							</Button>
						</div>
					</form>
				</CardContent>
			</Card>
		</div>

		<!-- 5. Recent Smart Notification Dispatch Log -->
		<Card class="rounded-2xl border-slate-200/80 bg-white shadow-xs overflow-hidden">
			<CardHeader class="pb-3 border-b border-slate-100 space-y-3">
				<div class="flex flex-wrap items-center justify-between gap-3">
					<CardTitle class="text-sm font-black text-slate-900 flex items-center gap-2">
						<Clock class="w-4 h-4 text-[#5B4DFF]" />
						<span>
							{t('recent_smart_notification_logs')} ({filteredLogs.length}{#if filteredLogs.length !== data.recent_logs.length} / {data.recent_logs.length}{/if})
						</span>
					</CardTitle>

					<div class="relative w-full sm:w-64">
						<Search class="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
						<input
							type="text"
							bind:value={logSearch}
							placeholder={t('search_name_phone_food_or_title')}
							class="w-full rounded-xl border border-slate-200 bg-slate-50/70 pl-8 pr-3 py-1.5 text-xs text-slate-800 placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/40 focus:border-[#5B4DFF]"
						/>
					</div>
				</div>

				<div class="flex items-center gap-1.5 flex-wrap">
					{#each LOG_FILTER_OPTIONS as opt}
						<button
							type="button"
							onclick={() => (logFilter = opt.key)}
							class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-bold border transition-all cursor-pointer {logFilter === opt.key
								? 'bg-[#5B4DFF] text-white border-[#5B4DFF]'
								: 'bg-slate-50 text-slate-600 border-slate-200 hover:border-slate-300'}"
						>
							{#if opt.icon}
								<opt.icon class="w-3 h-3 shrink-0" />
							{/if}
							<span>{opt.label}</span>
						</button>
					{/each}
				</div>
			</CardHeader>
			<CardContent class="p-0">
				{#if data.recent_logs.length === 0}
					<p class="text-xs text-slate-400 text-center py-8">{t('no_smart_notifications_sent_yet')}</p>
				{:else if filteredLogs.length === 0}
					<p class="text-xs text-slate-400 text-center py-8">{t('no_logs_match_your_filter_or_search')}</p>
				{:else}
					<div class="overflow-x-auto">
						<table class="w-full text-left text-xs">
							<thead class="bg-slate-50 border-b border-slate-200/80 text-[11px] font-bold text-slate-500 uppercase">
								<tr>
									<th class="px-4 py-3">{t('user')}</th>
									<th class="px-4 py-3">{t('trigger')}</th>
									<th class="px-4 py-3">{t('matched_food')}</th>
									<th class="px-4 py-3">{t('notification_message')}</th>
									<th class="px-4 py-3">{t('admin_col_status')}</th>
									<th class="px-4 py-3">{t('time')}</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-slate-100">
								{#each filteredLogs as log}
									<tr class="hover:bg-slate-50/70">
										<td class="px-4 py-3">
											<div class="font-bold text-slate-900">{log.user_name}</div>
											<div class="text-[10px] text-slate-400">{log.user_phone}</div>
										</td>
										<td class="px-4 py-3">
											<Badge class="text-[10px] font-bold uppercase {triggerBadgeClass(log.trigger_type)}">
												{log.trigger_type}
											</Badge>
										</td>
										<td class="px-4 py-3 font-bold text-emerald-700">
											{log.matched_food}
										</td>
										<td class="px-4 py-3 max-w-md">
											<div class="font-bold text-slate-900">{log.title}</div>
											<div class="text-[11px] text-slate-500 truncate">{log.body}</div>
										</td>
										<td class="px-4 py-3 whitespace-nowrap">
											{#if log.is_read}
												<Badge class="text-[10px] font-bold bg-emerald-50 text-emerald-700 border-emerald-200">
													{t('read')}
												</Badge>
											{:else}
												<Badge class="text-[10px] font-bold bg-slate-100 text-slate-600 border-slate-200">
													{t('unread')}
												</Badge>
											{/if}
										</td>
										<td class="px-4 py-3 text-[11px] text-slate-500 whitespace-nowrap">
											{new Date(log.created_at).toLocaleString('bn-BD')}
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			</CardContent>
		</Card>
	{:else}
		<div class="py-16 text-center bg-white rounded-2xl border border-slate-200/80 shadow-xs p-8 max-w-md mx-auto my-8 space-y-4">
			<div class="w-14 h-14 rounded-2xl bg-rose-50 text-rose-500 border border-rose-200 flex items-center justify-center mx-auto shadow-xs">
				<AlertCircle class="w-7 h-7" />
			</div>
			<div>
				<h2 class="text-base font-bold text-slate-900">{t('failed_to_load_smart_trigger_data')}</h2>
				<p class="text-xs text-slate-500 mt-1">{t('server_connection_lost_or_temporary_network_issue')}</p>
			</div>
			<div class="pt-2">
				<Button variant="outline" size="sm" onclick={() => loadOverview(false, true)} class="rounded-xl text-xs gap-1.5 cursor-pointer">
					<RefreshCw class="w-3.5 h-3.5" />
					<span>{t('pm_retry')}</span>
				</Button>
			</div>
		</div>
	{/if}
	{/if}
</div>
