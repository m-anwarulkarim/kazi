<script lang="ts">
	import { AlertTriangle, Bell, BellOff, Settings2, Volume2, VolumeX } from 'lucide-svelte';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { i18n } from '$lib/i18n/index.svelte.js';
	import { parseForm, firstInvalid } from '$lib/validation/zod-form';
	import { dispatchAlerts, thresholdSchema } from '../_lib/alerts.svelte';
	import type { Delay, DelayStage } from '../_lib/delays';
	import { entityRef, formatDigits } from '../_lib/helpers';

	let { delays, onopen }: { delays: Delay[]; onopen: (delay: Delay) => void } = $props();

	const tr = (bn: string, en: string) => (i18n.isBangla ? bn : en);

	const STAGES: { key: DelayStage; bn: string; en: string }[] = [
		{ key: 'merchant', bn: 'মার্চেন্ট গ্রহণ করেনি', en: 'Merchant not accepted' },
		{ key: 'unassigned', bn: 'রাইডার নেই', en: 'No rider' },
		{ key: 'pickup', bn: 'পিকআপে দেরি', en: 'Late pickup' },
		{ key: 'delivery', bn: 'ডেলিভারিতে দেরি', en: 'Late delivery' },
		{ key: 'gps', bn: 'রাইডারের GPS বন্ধ', en: 'Rider GPS silent' }
	];
	const stageLabel = (key: DelayStage) => {
		const s = STAGES.find((x) => x.key === key)!;
		return tr(s.bn, s.en);
	};

	let expanded = $state(false);
	let shown = $derived(expanded ? delays : delays.slice(0, 4));

	let settingsOpen = $state(false);
	let form = $state<Record<DelayStage, string>>({ merchant: '', unassigned: '', pickup: '', delivery: '', gps: '' });
	let errors = $state<Record<string, string>>({});

	function openSettings() {
		for (const s of STAGES) form[s.key] = String(dispatchAlerts.thresholds[s.key]);
		errors = {};
		settingsOpen = true;
	}

	async function saveSettings(e: SubmitEvent) {
		e.preventDefault();
		const result = parseForm(thresholdSchema, form);
		if (!result.ok) {
			errors = result.errors;
			const id = firstInvalid(
				STAGES.map((s) => s.key),
				result.errors
			);
			if (id) document.getElementById(`delay-${id}`)?.focus();
			return;
		}
		const saved = await dispatchAlerts.setThresholds(result.data);
		if (saved) {
			toast.success(tr('সব অ্যাডমিনের জন্য সময়সীমা সেভ হয়েছে', 'Delay limits saved for all admins'));
		} else {
			toast.warning(tr('শুধু এই ব্রাউজারে সেভ হয়েছে (অ্যাডমিন অনুমতি প্রয়োজন)', 'Saved locally only (admin permission required to sync)'));
		}
		settingsOpen = false;
	}

	async function toggleNotify() {
		const ok = await dispatchAlerts.setNotify(!dispatchAlerts.notify);
		if (!ok) toast.error(tr('ব্রাউজার নোটিফিকেশনের অনুমতি দেয়নি', 'The browser did not allow notifications'));
	}
</script>

<section
	class="rounded-2xl border p-3 {delays.length > 0 ? 'border-destructive/40 bg-destructive/5' : 'border-border bg-card'}"
	aria-label={tr('দেরি হওয়া কাজ', 'Delayed jobs')}
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h2 class="flex items-center gap-2 text-sm font-bold">
			<AlertTriangle class="size-4 {delays.length > 0 ? 'text-destructive' : 'text-muted-foreground'}" aria-hidden="true" />
			{delays.length > 0
				? tr(`${formatDigits(delays.length)}টি কাজে নজর দিতে হবে`, `${delays.length} ${delays.length === 1 ? 'job needs' : 'jobs need'} attention`)
				: tr('কোনো কাজ দেরিতে নেই', 'Nothing is running late')}
		</h2>
		<div class="flex items-center gap-1">
			<Button variant="ghost" size="icon-sm" onclick={() => dispatchAlerts.setSound(!dispatchAlerts.sound)} aria-pressed={dispatchAlerts.sound} aria-label={tr('সতর্কতার শব্দ', 'Alert sound')} title={tr('সতর্কতার শব্দ', 'Alert sound')}>
				{#if dispatchAlerts.sound}<Volume2 />{:else}<VolumeX class="text-muted-foreground" />{/if}
			</Button>
			<Button variant="ghost" size="icon-sm" onclick={toggleNotify} aria-pressed={dispatchAlerts.notify} aria-label={tr('ব্রাউজার নোটিফিকেশন', 'Browser notifications')} title={tr('ব্রাউজার নোটিফিকেশন', 'Browser notifications')}>
				{#if dispatchAlerts.notify}<Bell />{:else}<BellOff class="text-muted-foreground" />{/if}
			</Button>
			<Button variant="ghost" size="icon-sm" onclick={openSettings} aria-label={tr('সময়সীমা ঠিক করুন', 'Set time limits')} title={tr('সময়সীমা ঠিক করুন', 'Set time limits')}>
				<Settings2 />
			</Button>
		</div>
	</div>

	{#if delays.length > 0}
		<ul class="mt-2 grid gap-1.5 sm:grid-cols-2 {expanded ? 'max-h-72 overflow-y-auto' : ''}">
			{#each shown as delay (delay.key)}
				<li>
					<button
						type="button"
						onclick={() => onopen(delay)}
						class="flex w-full cursor-pointer items-center justify-between gap-2 rounded-xl border border-border bg-card px-3 py-2 text-left text-xs hover:border-destructive/60"
					>
						<span class="min-w-0">
							<span class="block truncate font-bold">{entityRef(delay.kind, delay.item)}</span>
							<span class="block truncate text-muted-foreground">{stageLabel(delay.stage)}</span>
						</span>
						{#if delay.minutes !== null}
							<span class="shrink-0 rounded-md bg-destructive/10 px-2 py-0.5 font-mono font-bold text-destructive">
								{formatDigits(delay.minutes)} {tr('মি.', 'm')}
							</span>
						{/if}
					</button>
				</li>
			{/each}
		</ul>
		{#if delays.length > 4}
			<Button variant="link" size="sm" class="mt-1 px-0" onclick={() => (expanded = !expanded)}>
				{expanded ? tr('কম দেখুন', 'Show fewer') : tr(`সব ${formatDigits(delays.length)}টি দেখুন`, `Show all ${delays.length}`)}
			</Button>
		{/if}
	{/if}
</section>

<Dialog.Root bind:open={settingsOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{tr('দেরির সময়সীমা (মিনিট)', 'Delay limits (minutes)')}</Dialog.Title>
			<Dialog.Description>
				{tr('বুকিংয়ের সময় থেকে গোনা হয়। সেভ করলে সব অ্যাডমিন ও ডিসপ্যাচারের জন্য একসাথে আপডেট হবে।', 'Counted from the booking time. Saved in the database and shared across all admins & dispatchers.')}
			</Dialog.Description>
		</Dialog.Header>
		<form class="space-y-3" novalidate onsubmit={saveSettings}>
			{#each STAGES as stage (stage.key)}
				<div class="space-y-1">
					<label class="text-sm font-medium" for="delay-{stage.key}">{tr(stage.bn, stage.en)}</label>
					<Input id="delay-{stage.key}" type="number" min="1" max="1440" bind:value={form[stage.key]} aria-invalid={!!errors[stage.key]} />
					{#if errors[stage.key]}
						<p class="text-xs text-destructive">{tr('১ থেকে ১৪৪০ এর মধ্যে পূর্ণ সংখ্যা দিন', 'Enter a whole number from 1 to 1440')}</p>
					{/if}
				</div>
			{/each}
			<Dialog.Footer>
				<Button type="submit">{tr('সংরক্ষণ করুন', 'Save')}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
