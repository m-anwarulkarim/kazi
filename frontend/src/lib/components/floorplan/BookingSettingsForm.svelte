<!-- Merchant booking rules: hours, slot length, turn times, buffers, pacing, guest table choice. -->
<script lang="ts">
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Plus, Trash2, Copy, Save, Loader2 } from 'lucide-svelte';
	import { WEEKDAYS, clone, type BookingSettings } from './types';

	let {
		value,
		isBn = false,
		saving = false,
		onsave
	}: {
		value: BookingSettings;
		isBn?: boolean;
		saving?: boolean;
		onsave: (s: BookingSettings) => void | Promise<void>;
	} = $props();

	// The parent remounts this form (via {#key}) after loading, so a one-time copy is intended.
	// svelte-ignore state_referenced_locally
	let s = $state<BookingSettings>(clone(value));
	if (!s.service_hours) s.service_hours = {};
	for (const d of WEEKDAYS) if (!s.service_hours[d]) s.service_hours[d] = [];

	let turnRows = $state(
		Object.entries(s.turn_times || {})
			.filter(([k]) => k !== 'default')
			.map(([k, v]) => ({ party: Number(k), minutes: v }))
			.sort((a, b) => a.party - b.party)
	);
	let turnDefault = $state(s.turn_times?.default ?? 120);
	let coversText = $state(s.max_covers_per_slot ? String(s.max_covers_per_slot) : '');

	const DAY_LABEL: Record<string, [string, string]> = {
		mon: ['Mon', 'সোম'],
		tue: ['Tue', 'মঙ্গল'],
		wed: ['Wed', 'বুধ'],
		thu: ['Thu', 'বৃহঃ'],
		fri: ['Fri', 'শুক্র'],
		sat: ['Sat', 'শনি'],
		sun: ['Sun', 'রবি']
	};
	const ZONES = [
		'Asia/Dhaka',
		'Asia/Kolkata',
		'Asia/Karachi',
		'Asia/Dubai',
		'Asia/Riyadh',
		'Asia/Singapore',
		'Asia/Kuala_Lumpur',
		'Europe/London',
		'Europe/Paris',
		'America/New_York',
		'America/Chicago',
		'America/Los_Angeles',
		'America/Toronto',
		'Australia/Sydney'
	];

	function copyMondayToAll() {
		const mon = s.service_hours.mon || [];
		for (const d of WEEKDAYS) s.service_hours[d] = mon.map((w) => ({ ...w }));
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		const turns: Record<string, number> = {};
		for (const r of turnRows) if (r.party > 0 && r.minutes > 0) turns[String(r.party)] = Number(r.minutes);
		turns.default = Number(turnDefault) || 120;
		const covers = Number(coversText);
		onsave({
			...s,
			turn_times: turns,
			max_covers_per_slot: coversText.trim() && covers > 0 ? covers : null,
			slot_interval_min: Number(s.slot_interval_min),
			buffer_min: Number(s.buffer_min),
			min_lead_min: Number(s.min_lead_min),
			max_advance_days: Number(s.max_advance_days),
			hold_no_show_min: Number(s.hold_no_show_min),
			max_party_size: Number(s.max_party_size)
		});
	}

	const inputCls =
		'h-9 w-full rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-3 text-sm text-slate-800 dark:text-slate-100 focus:border-[#00B860] focus:outline-none';
	const labelCls = 'text-xs font-bold text-slate-600 dark:text-slate-300';
</script>

<form onsubmit={submit} class="space-y-6">
	<section class="grid gap-3 sm:grid-cols-3">
		{#each [{ key: 'enabled', en: 'Accept online table bookings', bn: 'অনলাইনে টেবিল বুকিং নিন', hintEn: 'Turn off to pause all new bookings', hintBn: 'বন্ধ করলে নতুন বুকিং বন্ধ থাকবে' }, { key: 'auto_confirm', en: 'Confirm automatically', bn: 'স্বয়ংক্রিয়ভাবে কনফার্ম', hintEn: 'Guests get a confirmed table straight away', hintBn: 'অতিথি সাথে সাথে কনফার্ম টেবিল পাবেন' }, { key: 'allow_table_choice', en: 'Let guests pick a table', bn: 'অতিথি নিজে টেবিল বাছবেন', hintEn: 'Shows your floor plan while booking', hintBn: 'বুকিংয়ের সময় ফ্লোর প্ল্যান দেখাবে' }] as opt (opt.key)}
			<label class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200 dark:border-slate-800 p-4 cursor-pointer">
				<span>
					<span class="block text-sm font-bold text-slate-900 dark:text-white">{isBn ? opt.bn : opt.en}</span>
					<span class="block text-[11px] text-slate-500 mt-0.5">{isBn ? opt.hintBn : opt.hintEn}</span>
				</span>
				{#if opt.key === 'enabled'}
					<Switch bind:checked={s.enabled} />
				{:else if opt.key === 'auto_confirm'}
					<Switch bind:checked={s.auto_confirm} />
				{:else}
					<Switch bind:checked={s.allow_table_choice} />
				{/if}
			</label>
		{/each}
	</section>

	<section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
		<div class="space-y-1">
			<label class={labelCls} for="bs-interval">{isBn ? 'স্লটের ব্যবধান' : 'Time slots every'}</label>
			<select id="bs-interval" bind:value={s.slot_interval_min} class={inputCls}>
				{#each [10, 15, 20, 30, 60] as m}
					<option value={m}>{m} {isBn ? 'মিনিট' : 'min'}</option>
				{/each}
			</select>
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-buffer">{isBn ? 'পরিষ্কারের সময় (মিনিট)' : 'Cleaning buffer (min)'}</label>
			<input id="bs-buffer" type="number" min="0" max="60" bind:value={s.buffer_min} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-lead">{isBn ? 'কমপক্ষে কত আগে (মিনিট)' : 'Minimum notice (min)'}</label>
			<input id="bs-lead" type="number" min="0" max="1440" bind:value={s.min_lead_min} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-adv">{isBn ? 'সর্বোচ্চ কতদিন আগে' : 'Book up to (days ahead)'}</label>
			<input id="bs-adv" type="number" min="1" max="365" bind:value={s.max_advance_days} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-hold">{isBn ? 'দেরিতে আসলে টেবিল ধরে রাখুন (মিনিট)' : 'Hold table for late guests (min)'}</label>
			<input id="bs-hold" type="number" min="0" max="120" bind:value={s.hold_no_show_min} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-party">{isBn ? 'অনলাইনে সর্বোচ্চ অতিথি' : 'Largest online party'}</label>
			<input id="bs-party" type="number" min="1" max="80" bind:value={s.max_party_size} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-covers">{isBn ? 'প্রতি স্লটে সর্বোচ্চ অতিথি' : 'Max guests arriving per slot'}</label>
			<input id="bs-covers" type="number" min="1" placeholder={isBn ? 'সীমা নেই' : 'No limit'} bind:value={coversText} class={inputCls} />
		</div>
		<div class="space-y-1">
			<label class={labelCls} for="bs-tz">{isBn ? 'টাইমজোন' : 'Timezone'}</label>
			<input id="bs-tz" list="bs-zones" bind:value={s.timezone} class={inputCls} />
			<datalist id="bs-zones">
				{#each ZONES as z}<option value={z}></option>{/each}
			</datalist>
		</div>
	</section>

	<section class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-3">
		<div>
			<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">{isBn ? 'অতিথিরা কতক্ষণ বসেন' : 'How long guests stay'}</h3>
			<p class="text-[11px] text-slate-500">{isBn ? 'দলের আকার অনুযায়ী টেবিল কতক্ষণ আটকে থাকবে' : 'How long a table is held, by party size'}</p>
		</div>
		<div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
			{#each turnRows as row, i}
				<div class="flex items-center gap-2 text-sm">
					<span class="text-slate-500 shrink-0">{isBn ? 'সর্বোচ্চ' : 'Up to'}</span>
					<input type="number" min="1" max="80" bind:value={row.party} class="{inputCls} w-16!" aria-label={isBn ? 'অতিথি' : 'guests'} />
					<span class="text-slate-500 shrink-0">{isBn ? 'জন →' : 'guests →'}</span>
					<input type="number" min="15" max="480" step="5" bind:value={row.minutes} class="{inputCls} w-20!" aria-label={isBn ? 'মিনিট' : 'minutes'} />
					<span class="text-slate-500 shrink-0">{isBn ? 'মিনিট' : 'min'}</span>
					<button type="button" class="p-1.5 text-slate-400 hover:text-rose-500 cursor-pointer" onclick={() => turnRows.splice(i, 1)} aria-label={isBn ? 'মুছুন' : 'Remove'}>
						<Trash2 class="w-4 h-4" />
					</button>
				</div>
			{/each}
		</div>
		<div class="flex flex-wrap items-center gap-3 text-sm">
			<Button type="button" variant="outline" size="sm" class="rounded-xl gap-1 cursor-pointer" onclick={() => turnRows.push({ party: (turnRows.at(-1)?.party ?? 0) + 2, minutes: 90 })}>
				<Plus class="w-3.5 h-3.5" />
				{isBn ? 'সারি যোগ' : 'Add row'}
			</Button>
			<span class="text-slate-500">{isBn ? 'এর চেয়ে বড় দল:' : 'Larger parties:'}</span>
			<input type="number" min="15" max="480" step="5" bind:value={turnDefault} class="{inputCls} w-20!" aria-label={isBn ? 'বড় দলের মিনিট' : 'minutes for larger parties'} />
			<span class="text-slate-500">{isBn ? 'মিনিট' : 'min'}</span>
		</div>
	</section>

	<section class="rounded-2xl border border-slate-200 dark:border-slate-800 p-4 space-y-3">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<div>
				<h3 class="text-sm font-extrabold text-slate-900 dark:text-white">{isBn ? 'বসার সময়সূচি' : 'Seating hours'}</h3>
				<p class="text-[11px] text-slate-500">{isBn ? 'কোনো সময় না দিলে সেদিন বুকিং বন্ধ। রাত ১২টা পার হলেও চলবে (যেমন ১৮:০০–০২:০০)।' : 'No period = closed that day. Late nights work too (e.g. 18:00–02:00).'}</p>
			</div>
			<Button type="button" variant="outline" size="sm" class="rounded-xl gap-1 cursor-pointer" onclick={copyMondayToAll}>
				<Copy class="w-3.5 h-3.5" />
				{isBn ? 'সোমবারের মতো সব দিন' : 'Copy Monday to all'}
			</Button>
		</div>
		<div class="divide-y divide-slate-100 dark:divide-slate-800">
			{#each WEEKDAYS as d}
				<div class="flex flex-wrap items-center gap-2 py-2">
					<span class="w-14 text-sm font-bold text-slate-700 dark:text-slate-200">{isBn ? DAY_LABEL[d][1] : DAY_LABEL[d][0]}</span>
					{#if s.service_hours[d].length === 0}
						<span class="text-xs font-semibold text-rose-500">{isBn ? 'বন্ধ' : 'Closed'}</span>
					{/if}
					{#each s.service_hours[d] as win, wi}
						<span class="inline-flex items-center gap-1 rounded-xl bg-slate-50 dark:bg-slate-900 border border-slate-200 dark:border-slate-700 px-2 py-1">
							<input type="time" bind:value={win.open} class="bg-transparent text-sm focus:outline-none" aria-label={isBn ? 'খোলা' : 'opens'} />
							<span class="text-slate-400">–</span>
							<input type="time" bind:value={win.close} class="bg-transparent text-sm focus:outline-none" aria-label={isBn ? 'বন্ধ' : 'closes'} />
							<button type="button" class="p-0.5 text-slate-400 hover:text-rose-500 cursor-pointer" onclick={() => s.service_hours[d].splice(wi, 1)} aria-label={isBn ? 'মুছুন' : 'Remove'}>
								<Trash2 class="w-3.5 h-3.5" />
							</button>
						</span>
					{/each}
					{#if s.service_hours[d].length < 4}
						<button
							type="button"
							class="inline-flex items-center gap-1 text-xs font-bold text-[#00995a] hover:underline cursor-pointer"
							onclick={() => s.service_hours[d].push(s.service_hours[d].length ? { open: '18:00', close: '23:00' } : { open: '12:00', close: '23:00' })}
						>
							<Plus class="w-3.5 h-3.5" />{isBn ? 'সময় যোগ' : 'Add period'}
						</button>
					{/if}
				</div>
			{/each}
		</div>
	</section>

	<div class="flex justify-end">
		<Button type="submit" disabled={saving} class="rounded-xl bg-[#00EB79] text-[#04110D] hover:bg-[#00c766] font-bold gap-2 cursor-pointer">
			{#if saving}<Loader2 class="w-4 h-4 animate-spin" />{:else}<Save class="w-4 h-4" />{/if}
			{isBn ? 'বুকিং সেটিংস সেভ করুন' : 'Save booking settings'}
		</Button>
	</div>
</form>
