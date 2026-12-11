<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { Pencil, Check, X, Loader2 } from 'lucide-svelte';
	import AddressSearch, { type AddressSuggestion } from './address-search.svelte';

	interface SelectOption {
		value: string;
		label: string;
	}

	let {
		label,
		value = '',
		type = 'text',
		options = [],
		placeholder = 'Enter value...',
		mono = false,
		disabled = false,
		editMode = false,
		countryCode = '',
		onSelectPlace,
		onSave
	}: {
		label: string;
		value?: string | number | null;
		type?: 'text' | 'email' | 'tel' | 'select' | 'textarea' | 'number' | 'date' | 'address';
		options?: SelectOption[];
		placeholder?: string;
		mono?: boolean;
		disabled?: boolean;
		editMode?: boolean;
		countryCode?: string;
		onSelectPlace?: (place: AddressSuggestion) => Promise<void>;
		onSave: (nextValue: string) => Promise<void>;
	} = $props();

	let editing = $state(false);
	let saving = $state(false);
	let draft = $state('');
	let inputEl = $state<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement | null>(null);

	function normalizedValue(): string {
		if (value === null || value === undefined) return '';
		const raw = String(value).trim();
		if (type === 'date' && raw.length >= 10) {
			return raw.slice(0, 10);
		}
		return raw;
	}

	const displayValue = $derived.by(() => {
		const raw = normalizedValue();
		if (!raw) return '—';
		if (type === 'select' && options.length > 0) {
			const match = options.find((o) => o.value === raw);
			return match ? match.label : raw;
		}
		return raw;
	});

	async function enterEdit() {
		if (disabled || saving || editing) return;
		draft = normalizedValue();
		editing = true;
		await tick();
		if (inputEl) {
			inputEl.focus();
			if ('select' in inputEl && typeof inputEl.select === 'function' && type !== 'select' && type !== 'date') {
				inputEl.select();
			}
		}
	}

	function cancelEdit() {
		if (saving) return;
		editing = false;
		draft = normalizedValue();
	}

	async function commitSave() {
		if (saving) return;
		const trimmed = String(draft ?? '').trim();
		const current = normalizedValue();
		if (trimmed === current) {
			editing = false;
			return;
		}
		saving = true;
		try {
			await onSave(trimmed);
			editing = false;
		} catch (err: unknown) {
			// Roll back draft cleanly on failure
			draft = normalizedValue();
			const msg =
				err && typeof err === 'object' && 'message' in err && typeof (err as any).message === 'string'
					? (err as any).message
					: `Failed to update ${label}`;
			toast.error(msg);
		} finally {
			saving = false;
		}
	}

	async function handleAddressPick(place: AddressSuggestion) {
		draft = place.display_name;
		if (onSelectPlace) {
			saving = true;
			try {
				await onSelectPlace(place);
				editing = false;
			} catch (err: unknown) {
				draft = normalizedValue();
				const msg =
					err && typeof err === 'object' && 'message' in err && typeof (err as any).message === 'string'
						? (err as any).message
						: `Failed to update ${label}`;
				toast.error(msg);
			} finally {
				saving = false;
			}
		} else {
			void commitSave();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') {
			e.preventDefault();
			cancelEdit();
		} else if (e.key === 'Enter' && type !== 'textarea') {
			e.preventDefault();
			void commitSave();
		} else if (e.key === 'Enter' && type === 'textarea' && (e.ctrlKey || e.metaKey)) {
			e.preventDefault();
			void commitSave();
		}
	}
	function handleContainerClick() {
		if (editMode && !disabled && !editing) {
			void enterEdit();
		}
	}
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
	class="group min-w-0 w-full rounded-xl border px-3.5 py-2.5 transition-colors {editMode && !disabled && !editing
		? 'border-dashed border-[#5B4DFF]/55 bg-indigo-50/35 dark:bg-indigo-950/20 hover:border-[#5B4DFF] hover:bg-white dark:hover:bg-slate-900 cursor-pointer'
		: 'border-slate-200/80 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-900/60'} {!disabled && !editing && !editMode
		? 'hover:border-[#5B4DFF]/40 hover:bg-white dark:hover:bg-slate-900 cursor-text'
		: ''}"
	onclick={handleContainerClick}
	ondblclick={enterEdit}
	role="group"
	aria-label={label}
>
	<div class="flex items-center justify-between gap-2 mb-1">
		<span class="text-[11px] font-bold uppercase tracking-wider text-slate-400 dark:text-slate-500">
			{label}
		</span>
		{#if !disabled && !editing}
			<button
				type="button"
				onclick={(e) => {
					e.stopPropagation();
					void enterEdit();
				}}
				title={editMode ? `Click to edit ${label}` : `Double-click or click to edit ${label}`}
				aria-label="Edit {label}"
				class="{editMode
					? 'opacity-100 bg-[#5B4DFF]/10'
					: 'opacity-0 group-hover:opacity-100 focus:opacity-100'} inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-bold text-[#5B4DFF] hover:bg-[#5B4DFF]/15 transition-opacity cursor-pointer"
			>
				<Pencil class="w-3 h-3" />
				<span class="hidden sm:inline">Edit</span>
			</button>
		{/if}
	</div>

	{#if editing}
		<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
		<div class="w-full min-w-0 space-y-1.5" onclick={(e) => e.stopPropagation()}>
			{#if type === 'select'}
				<select
					bind:this={inputEl}
					bind:value={draft}
					disabled={saving}
					onkeydown={handleKeydown}
					class="w-full min-w-0 h-8.5 px-2.5 rounded-lg border border-[#5B4DFF] bg-white dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
				>
					{#each options as opt (opt.value)}
						<option value={opt.value}>{opt.label}</option>
					{/each}
				</select>
			{:else if type === 'textarea'}
				<textarea
					bind:this={inputEl}
					bind:value={draft}
					disabled={saving}
					rows={2}
					{placeholder}
					onkeydown={handleKeydown}
					class="w-full min-w-0 px-2.5 py-1.5 rounded-lg border border-[#5B4DFF] bg-white dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
				></textarea>
			{:else if type === 'address'}
				<div class="flex-1 min-w-0">
					<AddressSearch
						bind:value={draft}
						{countryCode}
						{placeholder}
						disabled={saving}
						autofocus
						onkeydown={handleKeydown}
						onselect={handleAddressPick}
						inputClass="w-full h-8.5 pl-8 pr-8 rounded-lg border border-[#5B4DFF] bg-white dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
					/>
				</div>
			{:else if type === 'number'}
				<input
					bind:this={inputEl}
					type="number"
					step="any"
					bind:value={draft}
					disabled={saving}
					{placeholder}
					onkeydown={handleKeydown}
					class="w-full min-w-0 h-8.5 px-2.5 rounded-lg border border-[#5B4DFF] bg-white dark:bg-slate-950 text-xs font-semibold font-mono text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25"
				/>
			{:else}
				<input
					bind:this={inputEl}
					{type}
					bind:value={draft}
					disabled={saving}
					{placeholder}
					onkeydown={handleKeydown}
					class="w-full min-w-0 h-8.5 px-2.5 rounded-lg border border-[#5B4DFF] bg-white dark:bg-slate-950 text-xs font-semibold text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#5B4DFF]/25 {mono
						? 'font-mono'
						: ''}"
				/>
			{/if}

			<div class="flex flex-wrap items-center justify-between gap-1.5 pt-0.5">
				<span class="text-[10px] text-slate-400 dark:text-slate-500 hidden sm:inline">
					{type === 'textarea' ? 'Ctrl+Enter to save · Esc' : 'Enter to save · Esc'}
				</span>
				<div class="flex flex-wrap items-center gap-1.5 ml-auto">
					<button
						type="button"
						onclick={(e) => {
							e.stopPropagation();
							cancelEdit();
						}}
						disabled={saving}
						title="Cancel (Esc)"
						aria-label="Cancel editing {label}"
						class="h-7 px-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-slate-600 hover:text-slate-900 text-[11px] font-semibold inline-flex items-center gap-1 cursor-pointer disabled:opacity-60 transition-colors"
					>
						<X class="w-3 h-3" />
						<span>Cancel</span>
					</button>
					<button
						type="button"
						onclick={(e) => {
							e.stopPropagation();
							void commitSave();
						}}
						disabled={saving}
						title="Save (Enter)"
						aria-label="Save {label}"
						class="h-7 px-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold inline-flex items-center gap-1 cursor-pointer disabled:opacity-60 transition-colors"
					>
						{#if saving}
							<Loader2 class="w-3 h-3 animate-spin" />
						{:else}
							<Check class="w-3 h-3" />
						{/if}
						<span>Save</span>
					</button>
				</div>
			</div>
		</div>
	{:else}
		<div
			class="text-sm font-bold text-slate-900 dark:text-white min-w-0 {type === 'email' || mono ? 'break-all' : 'break-words'} {mono ? 'font-mono text-xs' : ''} {displayValue === '—'
				? 'text-slate-400 font-normal'
				: ''}"
		>
			{displayValue}
		</div>
	{/if}
</div>
