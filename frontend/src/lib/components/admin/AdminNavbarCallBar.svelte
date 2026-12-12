<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { callStore } from '$lib/stores/call.svelte';
	import { i18n, t } from '$lib/i18n/index.svelte.js';
	import { Phone, PhoneIncoming, PhoneOff, Mic, MicOff, Headphones, UserSearch } from 'lucide-svelte';

	let {
		onOpenCallerLookup
	}: {
		onOpenCallerLookup?: (phoneVal?: string, userIdVal?: string) => void;
	} = $props();

	let isBn = $derived(i18n.isBangla);

	let topIncoming = $derived(callStore.incomingCalls[0] ?? null);
	let queueExtra = $derived(Math.max(0, callStore.incomingCalls.length - 1));
	let activeCall = $derived(callStore.roleMode === 'agent' ? callStore.activeCall : null);

	let lastAutoPopCallId = '';

	function openCallerLookup(phoneVal = '', userIdVal = '') {
		onOpenCallerLookup?.(phoneVal, userIdVal);
	}

	async function acceptAndInspect(call: { id: string; caller_phone?: string; caller_id?: string | null }) {
		await callStore.acceptCall(call.id);
		openCallerLookup(call.caller_phone || '', call.caller_id || '');
	}

	// Auto screen-pop caller 360° profile whenever an agent connects to a new call
	$effect(() => {
		if (activeCall && callStore.callState === 'connected' && activeCall.id !== lastAutoPopCallId) {
			lastAutoPopCallId = activeCall.id;
			if (activeCall.caller_phone || activeCall.caller_id) {
				openCallerLookup(activeCall.caller_phone || '', activeCall.caller_id || '');
			}
		}
	});

	onMount(() => {
		callStore.startAdminPolling();
	});

	onDestroy(() => {
		callStore.stopAdminPolling();
	});
</script>

{#if activeCall && callStore.callState === 'connected'}
	<!-- Active Connected Call Pill right in Admin Navbar -->
	<div
		class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-emerald-500/15 border border-emerald-500/40 text-emerald-700 dark:text-[#00EB79] shadow-sm max-w-[370px]"
	>
		<span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse shrink-0"></span>
		<div class="min-w-0 leading-tight">
			<p class="text-[11px] font-extrabold truncate text-slate-900 dark:text-white">
				{activeCall.caller_name}
				{#if activeCall.order_ref}
					<span class="font-mono text-[10px] text-amber-600 dark:text-amber-300 ml-1">
						#{activeCall.order_ref}
					</span>
				{:else if activeCall.caller_phone}
					<span class="font-mono font-normal text-[10px] text-slate-500 dark:text-slate-300">
						· {activeCall.caller_phone}
					</span>
				{/if}
			</p>
			<p class="text-[10px] font-bold text-emerald-600 dark:text-[#00EB79] font-mono flex items-center gap-1.5">
				<span>LIVE {callStore.formatTimer(callStore.elapsedSec)}</span>
				{#if callStore.isRecording}
					<span class="text-[9px] text-rose-500 font-black">● REC</span>
				{/if}
			</p>
		</div>
		<div class="flex items-center gap-1 shrink-0 ml-1">
			<button
				type="button"
				onclick={() => openCallerLookup(activeCall?.caller_phone || '', activeCall?.caller_id || '')}
				title={t('ui_view_caller_360_details')}
				class="h-7 px-2 rounded-full bg-emerald-600 hover:bg-emerald-700 text-white text-[10px] font-black flex items-center gap-1 cursor-pointer"
			>
				<UserSearch class="w-3 h-3" />
				<span>360°</span>
			</button>
			<a
				href="/admin/call-center"
				title={t('ui_lbl_3_way_conference_transfer')}
				class="h-7 px-2 rounded-full bg-white/80 dark:bg-white/10 text-[10px] font-black text-slate-700 dark:text-white flex items-center hover:bg-slate-200"
			>
				3-Way
			</a>
			<button
				type="button"
				onclick={() => callStore.toggleMute()}
				title={callStore.muted ? 'Unmute' : 'Mute'}
				class="w-7 h-7 rounded-full flex items-center justify-center transition-colors cursor-pointer {callStore.muted
					? 'bg-amber-500 text-white'
					: 'bg-white/80 dark:bg-white/10 text-slate-700 dark:text-white hover:bg-slate-200 dark:hover:bg-white/20'}"
			>
				{#if callStore.muted}
					<MicOff class="w-3.5 h-3.5" />
				{:else}
					<Mic class="w-3.5 h-3.5" />
				{/if}
			</button>
			<button
				type="button"
				onclick={() => callStore.endCall()}
				title={t('ui_end_call')}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-700 text-white flex items-center justify-center shadow-xs cursor-pointer transition-colors"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else if topIncoming}
	<!-- Live Ringing Incoming Call Pill right in Admin Navbar -->
	<div
		class="flex items-center gap-2.5 px-3 py-1.5 rounded-full bg-gradient-to-r from-emerald-600 to-teal-600 text-white shadow-lg shadow-emerald-600/30 ring-2 ring-[#00EB79]/70 animate-pulse max-w-[400px]"
	>
		<div class="w-7 h-7 rounded-full bg-white/20 flex items-center justify-center shrink-0">
			<PhoneIncoming class="w-4 h-4 animate-bounce" />
		</div>
		<div class="min-w-0 leading-tight">
			<div class="flex items-center gap-1.5">
				<span class="text-xs font-black truncate">{topIncoming.caller_name}</span>
				<span class="px-1.5 py-0.2 rounded bg-black/25 text-[9px] font-bold uppercase shrink-0">
					{topIncoming.caller_role}
				</span>
				{#if topIncoming.order_ref}
					<span class="px-1.5 rounded bg-amber-400 text-slate-950 text-[9px] font-mono font-black shrink-0">
						#{topIncoming.order_ref}
					</span>
				{/if}
				{#if queueExtra > 0}
					<span class="px-1.5 rounded-full bg-white text-slate-950 text-[9px] font-black shrink-0">
						+{queueExtra}
					</span>
				{/if}
			</div>
			<p class="text-[10px] text-emerald-100 truncate font-mono">
				{topIncoming.caller_phone || topIncoming.topic}
			</p>
		</div>
		<div class="flex items-center gap-1.5 shrink-0 ml-1">
			<button
				type="button"
				onclick={() => openCallerLookup(topIncoming.caller_phone || '', topIncoming.caller_id || '')}
				title={t('ui_preview_caller_360')}
				class="h-7 px-2 rounded-full bg-white/20 hover:bg-white/30 text-white text-[10px] font-black flex items-center gap-1 cursor-pointer"
			>
				<UserSearch class="w-3 h-3" />
				<span class="hidden md:inline">360°</span>
			</button>
			<button
				type="button"
				onclick={() => acceptAndInspect(topIncoming)}
				title={t('ui_accept_call')}
				class="h-7 px-2.5 rounded-full bg-[#00EB79] hover:bg-emerald-300 text-[#04110D] text-[11px] font-black flex items-center gap-1 shadow-sm cursor-pointer transition-transform active:scale-95"
			>
				<Phone class="w-3 h-3" />
				<span class="hidden sm:inline">{t('ui_accept')}</span>
			</button>
			<button
				type="button"
				onclick={() => callStore.rejectCall(topIncoming.id)}
				title={t('ui_decline_call')}
				class="w-7 h-7 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-sm cursor-pointer transition-transform active:scale-95"
			>
				<PhoneOff class="w-3.5 h-3.5" />
			</button>
		</div>
	</div>
{:else}
	<!-- Compact Phone Lookup + Call Center Shortcuts when idle -->
	<div class="hidden sm:inline-flex items-center gap-1.5 shrink-0">
		<button
			type="button"
			onclick={() => openCallerLookup('', '')}
			title={t('ui_lookup_customer_merchant_by_phone')}
			aria-label={t('ui_phone_lookup')}
			class="inline-flex items-center justify-center gap-1.5 w-9 h-9 2xl:w-auto 2xl:px-2.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 hover:border-emerald-400 text-slate-600 dark:text-slate-300 hover:text-emerald-600 dark:hover:text-[#00EB79] text-xs font-bold transition-colors cursor-pointer shrink-0"
		>
			<UserSearch class="w-4 h-4 2xl:w-3.5 2xl:h-3.5 shrink-0" />
			<span class="hidden 2xl:inline whitespace-nowrap">{t('ui_phone_lookup')}</span>
		</button>
		<a
			href="/admin/call-center"
			title={t('ui_live_call_center')}
			aria-label={t('ui_call_center')}
			class="inline-flex items-center justify-center gap-1.5 w-9 h-9 2xl:w-auto 2xl:px-2.5 rounded-xl border border-slate-200 dark:border-white/10 bg-slate-50 dark:bg-white/5 hover:border-emerald-400 text-slate-600 dark:text-slate-300 hover:text-emerald-600 dark:hover:text-[#00EB79] text-xs font-bold transition-colors shrink-0"
		>
			<Headphones class="w-4 h-4 2xl:w-3.5 2xl:h-3.5 shrink-0" />
			<span class="hidden 2xl:inline whitespace-nowrap">{t('ui_call_center')}</span>
		</a>
	</div>
{/if}
