<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { callStore, type CallPolicySettings } from '$lib/stores/call.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Card, CardContent } from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { toast } from 'svelte-sonner';
	import { ShieldCheck, Save, Power, Lock, Clock, Volume2, Loader2 } from 'lucide-svelte';

	let isBn = $derived(i18n.isBangla);
	let loading = $state(true);
	let saving = $state(false);
	let cfg = $state<CallPolicySettings>({ ...callStore.policy });

	const ROLE_SWITCHES: Array<{
		key: keyof CallPolicySettings;
		titleBn: string;
		titleEn: string;
		descBn: string;
		descEn: string;
	}> = [
		{
			key: 'allow_guest_to_support',
			titleBn: '১. Guest (লগইন ছাড়া ভিজিটর) → Support',
			titleEn: '1. Guest Visitor → Support',
			descBn: 'লগইন ছাড়া ওয়েবসাইট ভিজিটররা সাপোর্টে ফ্রি কল দিতে পারবে কিনা',
			descEn: 'Allow unauthenticated website visitors to call Support'
		},
		{
			key: 'allow_customer_to_support',
			titleBn: '২. Customer → Support',
			titleEn: '2. Customer → Support',
			descBn: 'লগইন করা কাস্টমাররা সাপোর্ট ও অর্ডার পেজ থেকে হেল্পলাইনে কল দিতে পারবে',
			descEn: 'Allow logged-in customers to call Support'
		},
		{
			key: 'allow_customer_to_merchant_preorder',
			titleBn: '৩. Customer → Merchant (অর্ডারের আগে স্টোর পেজ থেকে)',
			titleEn: '3. Customer → Merchant (Pre-Order Store Inquiry)',
			descBn: 'অর্ডার দেওয়ার আগেই স্টোর পেজ থেকে কাস্টমার স্টোরে কল দিতে পারবে কিনা (বা নির্দিষ্ট স্টোর থেকে অন করা যাবে)',
			descEn: 'Global toggle for pre-order store inquiry calls on store pages'
		},
		{
			key: 'allow_customer_to_merchant_order',
			titleBn: '৪. Customer → Merchant (চলমান অর্ডারে)',
			titleEn: '4. Customer → Merchant (Active Order)',
			descBn: 'অর্ডার দেওয়ার পর ট্র্যাকিং পেজ থেকে কাস্টমার স্টোরে কল দিতে পারবে কিনা',
			descEn: 'Allow customers with an active order to call the store'
		},
		{
			key: 'allow_customer_rider_calls',
			titleBn: '৫. Customer ↔ Rider (চলমান ডেলিভারি ও রাইডে)',
			titleEn: '5. Customer ↔ Rider (Active Delivery & Ride)',
			descBn: 'চলমান ফুড, পার্সেল ও রাইডে কাস্টমার এবং রাইডার নম্বর-মাস্কড কল দিতে পারবে',
			descEn: 'Allow number-masked calls between customer and rider during active delivery/ride'
		},
		{
			key: 'allow_merchant_to_support',
			titleBn: '৬. Merchant → Support',
			titleEn: '6. Merchant → Support',
			descBn: 'স্টোর মালিক মার্চেন্ট প্যানেল থেকে সাপোর্টে কল দিতে পারবে',
			descEn: 'Allow merchants to call Admin Support'
		},
		{
			key: 'allow_merchant_to_customer',
			titleBn: '৭. Merchant → Customer (চলমান অর্ডারে)',
			titleEn: '7. Merchant → Customer (Active Order)',
			descBn: 'স্টক আউট বা কাস্টমাইজেশনের জন্য মার্চেন্ট চলমান অর্ডারের কাস্টমারকে কল দিতে পারবে',
			descEn: 'Allow merchants to call the customer of an active order'
		},
		{
			key: 'allow_merchant_to_rider',
			titleBn: '৮. Merchant → Rider (চলমান অর্ডারে)',
			titleEn: '8. Merchant → Rider (Active Order)',
			descBn: 'পিকআপ সমন্বয়ের জন্য মার্চেন্ট চলমান অর্ডারের অ্যাসাইনড রাইডারকে কল দিতে পারবে',
			descEn: 'Allow merchants to call the assigned rider of an active order'
		},
		{
			key: 'allow_rider_to_support',
			titleBn: '৯. Rider → Support',
			titleEn: '9. Rider → Support',
			descBn: 'রাইডার অ্যাপ ও টপবার থেকে সাপোর্ট হেল্পলাইনে ফ্রি কল দিতে পারবে',
			descEn: 'Allow riders to call Admin Support'
		},
		{
			key: 'allow_rider_to_merchant',
			titleBn: '১০. Rider → Merchant (পিকআপের সময়)',
			titleEn: '10. Rider → Merchant (Active Pickup)',
			descBn: 'পিকআপের সময় রাইডার সরাসরি ওই অর্ডারের রেস্টুরেন্ট/স্টোরে ফ্রি কল দিতে পারবে',
			descEn: 'Allow riders to call the store during active order pickup'
		}
	];

	async function loadSettings() {
		loading = true;
		try {
			const res = await api.get<CallPolicySettings>('/calls/settings');
			if (res.success && res.data) {
				cfg = { ...cfg, ...res.data };
			}
		} catch {
			// ignore
		} finally {
			loading = false;
		}
	}

	async function saveSettings() {
		if (saving) return;
		saving = true;
		try {
			const res = await api.put<CallPolicySettings>('/calls/settings', cfg);
			if (res.success && res.data) {
				cfg = { ...cfg, ...res.data };
				await callStore.refreshPolicy();
				toast.success(t('ui_call_governance_settings_saved'));
			} else {
				toast.error(res.message || 'Failed to save settings');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Failed to save settings');
		} finally {
			saving = false;
		}
	}

	function toggleBool(key: keyof CallPolicySettings) {
		(cfg as any)[key] = !Boolean(cfg[key]);
	}

	onMount(() => {
		loadSettings();
	});
</script>

{#if loading}
	<Card class="rounded-3xl">
		<CardContent class="p-10 text-center text-xs text-muted-foreground">
			<Loader2 class="w-6 h-6 animate-spin mx-auto mb-2 text-primary" />
			{t('ui_loading_call_governance')}
		</CardContent>
	</Card>
{:else}
	<div class="space-y-5">
		<!-- Master Switch Banner -->
		<Card class="rounded-3xl border-2 {cfg.master_enabled ? 'border-emerald-500/40' : 'border-rose-500/50'}">
			<CardContent class="p-5 flex flex-wrap items-center justify-between gap-4">
				<div class="flex items-center gap-3">
					<div
						class="w-11 h-11 rounded-2xl flex items-center justify-center shrink-0 {cfg.master_enabled
							? 'bg-emerald-500/15 text-emerald-500'
							: 'bg-rose-500/15 text-rose-500'}"
					>
						<Power class="w-5 h-5" />
					</div>
					<div>
						<div class="flex items-center gap-2">
							<h2 class="text-base font-black text-foreground">
								{t('ui_master_in_app_calling_switch')}
							</h2>
							<Badge class={cfg.master_enabled ? 'bg-emerald-500/15 text-emerald-500' : 'bg-rose-500/15 text-rose-500'}>
								{cfg.master_enabled ? 'ACTIVE' : 'PAUSED'}
							</Badge>
						</div>
						<p class="text-xs text-muted-foreground mt-0.5">
							{t('ui_when_paused_all_non_admin_calls_across_the')}
						</p>
					</div>
				</div>

				<div class="flex items-center gap-2.5">
					<button
						type="button"
						onclick={() => (cfg.master_enabled = !cfg.master_enabled)}
						class="h-10 px-4 rounded-xl text-xs font-black cursor-pointer transition-colors {cfg.master_enabled
							? 'bg-rose-500/15 text-rose-600 hover:bg-rose-500/25'
							: 'bg-[#00EB79] text-[#04110D] hover:bg-emerald-400'}"
					>
						{cfg.master_enabled
							? t('ui_pause_calling')
							: t('ui_enable_calling')}
					</button>

					<Button
						onclick={saveSettings}
						disabled={saving}
						class="h-10 px-5 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] font-black text-xs cursor-pointer"
					>
						{#if saving}
							<Loader2 class="w-4 h-4 mr-1.5 animate-spin" />
						{:else}
							<Save class="w-4 h-4 mr-1.5" />
						{/if}
						{t('ui_save_policy')}
					</Button>
				</div>
			</CardContent>
		</Card>

		<!-- 10 Role-to-Role Permission Matrix -->
		<Card class="rounded-3xl">
			<CardContent class="p-5 space-y-4">
				<div class="flex items-center gap-2">
					<ShieldCheck class="w-5 h-5 text-[#00EB79]" />
					<h3 class="text-sm font-black text-foreground">
						{t('ui_role_to_role_call_permission_matrix_10_swi')}
					</h3>
				</div>

				<div class="grid grid-cols-1 md:grid-cols-2 gap-3">
					{#each ROLE_SWITCHES as item (item.key)}
						{@const enabled = Boolean(cfg[item.key])}
						<div
							class="p-3.5 rounded-2xl border transition-colors flex items-center justify-between gap-3 {enabled
								? 'border-emerald-500/30 bg-emerald-500/5'
								: 'border-border bg-muted/30'}"
						>
							<div class="min-w-0">
								<p class="text-xs font-extrabold text-foreground">
									{isBn ? item.titleBn : item.titleEn}
								</p>
								<p class="text-[11px] text-muted-foreground mt-0.5 leading-snug">
									{isBn ? item.descBn : item.descEn}
								</p>
							</div>
							<button
								type="button"
								onclick={() => toggleBool(item.key)}
								class="shrink-0 w-14 h-7 rounded-full p-1 transition-colors cursor-pointer flex items-center {enabled
									? 'bg-[#00EB79] justify-end'
									: 'bg-slate-300 dark:bg-slate-700 justify-start'}"
								aria-label={isBn ? item.titleBn : item.titleEn}
							>
								<span class="w-5 h-5 rounded-full bg-white shadow-sm block"></span>
							</button>
						</div>
					{/each}
				</div>
			</CardContent>
		</Card>

		<!-- Privacy Masking, Auto Recording & Security Limits -->
		<div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
			<Card class="rounded-3xl">
				<CardContent class="p-5 space-y-4">
					<h3 class="text-sm font-black text-foreground flex items-center gap-2">
						<Lock class="w-4 h-4 text-primary" />
						{t('ui_privacy_masking_auto_recording')}
					</h3>

					<div class="space-y-3">
						<div class="flex items-center justify-between gap-3 p-3 rounded-2xl border border-border">
							<div>
								<p class="text-xs font-bold text-foreground">
									{t('ui_mask_customer_rider_phone')}
								</p>
								<p class="text-[11px] text-muted-foreground">
									{t('ui_hide_real_phone_numbers_between_customer_a')}
								</p>
							</div>
							<input type="checkbox" bind:checked={cfg.mask_customer_rider_phone} class="w-4 h-4 accent-emerald-500 cursor-pointer" />
						</div>

						<div class="flex items-center justify-between gap-3 p-3 rounded-2xl border border-border">
							<div>
								<p class="text-xs font-bold text-foreground">
									{t('ui_mask_customer_merchant_phone')}
								</p>
								<p class="text-[11px] text-muted-foreground">
									{t('ui_hide_real_phone_numbers_between_customer_a_2')}
								</p>
							</div>
							<input type="checkbox" bind:checked={cfg.mask_customer_merchant_phone} class="w-4 h-4 accent-emerald-500 cursor-pointer" />
						</div>

						<div class="p-3 rounded-2xl border border-border space-y-2">
							<label for="rec-mode" class="text-xs font-bold text-foreground flex items-center gap-1.5">
								<Volume2 class="w-3.5 h-3.5 text-violet-500" />
								{t('ui_auto_call_recording_mode')}
							</label>
							<select
								id="rec-mode"
								bind:value={cfg.recording_mode}
								class="w-full h-9 px-3 rounded-xl border border-border bg-background text-xs font-semibold"
							>
								<option value="all_calls">{t('ui_record_all_calls')}</option>
								<option value="support_only">{t('ui_support_calls_only')}</option>
								<option value="off">{t('ui_recording_off')}</option>
							</select>
						</div>
					</div>
				</CardContent>
			</Card>

			<Card class="rounded-3xl">
				<CardContent class="p-5 space-y-4">
					<h3 class="text-sm font-black text-foreground flex items-center gap-2">
						<Clock class="w-4 h-4 text-primary" />
						{t('ui_timeouts_rate_limits_support_hours')}
					</h3>

					<div class="grid grid-cols-2 gap-3 text-xs">
						<div class="space-y-1">
							<label for="ring-to" class="font-bold text-muted-foreground">
								{t('ui_ring_timeout_sec')}
							</label>
							<input id="ring-to" type="number" min="15" max="180" bind:value={cfg.ring_timeout_sec} class="w-full h-9 px-3 rounded-xl border border-border bg-background font-mono" />
						</div>
						<div class="space-y-1">
							<label for="max-dur" class="font-bold text-muted-foreground">
								{t('ui_max_call_duration_min')}
							</label>
							<input id="max-dur" type="number" min="1" max="120" bind:value={cfg.max_call_duration_min} class="w-full h-9 px-3 rounded-xl border border-border bg-background font-mono" />
						</div>
						<div class="space-y-1">
							<label for="grace-min" class="font-bold text-muted-foreground">
								{t('ui_post_delivery_grace_min')}
							</label>
							<input id="grace-min" type="number" min="0" max="120" bind:value={cfg.post_delivery_grace_min} class="w-full h-9 px-3 rounded-xl border border-border bg-background font-mono" />
						</div>
						<div class="space-y-1">
							<label for="rate-lim" class="font-bold text-muted-foreground">
								{t('ui_max_calls_minute')}
							</label>
							<input id="rate-lim" type="number" min="1" max="30" bind:value={cfg.rate_limit_per_min} class="w-full h-9 px-3 rounded-xl border border-border bg-background font-mono" />
						</div>
					</div>

					<div class="p-3 rounded-2xl border border-border space-y-2.5">
						<div class="flex items-center justify-between">
							<span class="text-xs font-bold text-foreground">
								{t('ui_lbl_24_7_support_line_open')}
							</span>
							<input type="checkbox" bind:checked={cfg.support_24x7} class="w-4 h-4 accent-emerald-500 cursor-pointer" />
						</div>

						{#if !cfg.support_24x7}
							<div class="grid grid-cols-2 gap-2 text-xs">
								<div>
									<span class="text-[11px] text-muted-foreground">{t('ui_open_hour_0_23')}</span>
									<input type="number" min="0" max="23" bind:value={cfg.support_open_hour} class="w-full h-8 px-2.5 rounded-lg border border-border bg-background font-mono mt-0.5" />
								</div>
								<div>
									<span class="text-[11px] text-muted-foreground">{t('ui_close_hour_0_23')}</span>
									<input type="number" min="0" max="23" bind:value={cfg.support_close_hour} class="w-full h-8 px-2.5 rounded-lg border border-border bg-background font-mono mt-0.5" />
								</div>
							</div>
						{/if}

						<input
							type="text"
							bind:value={cfg.offline_message_bn}
							placeholder={t('ui_offline_message')}
							class="w-full h-8 px-2.5 rounded-lg border border-border bg-background text-xs"
						/>
					</div>

					<Button
						onclick={saveSettings}
						disabled={saving}
						class="w-full h-10 rounded-xl bg-[#00EB79] hover:bg-emerald-400 text-[#04110D] font-black text-xs cursor-pointer"
					>
						<Save class="w-4 h-4 mr-1.5" />
						{t('ui_save_all_call_rules')}
					</Button>
				</CardContent>
			</Card>
		</div>
	</div>
{/if}
