<script lang="ts">
	import type { Icon as LucideIcon } from 'lucide-svelte';
	import type { FullAutoFill } from 'svelte/elements';
	import { Eye, EyeOff, CheckCircle2 } from 'lucide-svelte';
	import { i18n } from '$lib/i18n/index.svelte.js';

	interface Props {
		id: string;
		label: string;
		value: string;
		type?: 'text' | 'tel' | 'email' | 'password';
		icon?: any;
		placeholder?: string;
		autocomplete?: any;
		inputmode?: 'text' | 'numeric' | 'tel' | 'email';
		maxlength?: number;
		error?: string;
		hint?: string;
		valid?: boolean;
		/** Shown on the right of the label row (e.g. "Forgot password?"). */
		labelAside?: { href: string; text: string };
		autofocus?: boolean;
		oninput?: () => void;
	}

	let {
		id,
		label,
		value = $bindable(),
		type = 'text',
		icon: Icon,
		placeholder,
		autocomplete,
		inputmode,
		maxlength,
		error,
		hint,
		valid = false,
		labelAside,
		autofocus = false,
		oninput
	}: Props = $props();

	let show = $state(false);
	const isPassword = $derived(type === 'password');
	const describedBy = $derived(error ? `${id}-err` : hint ? `${id}-hint` : undefined);
</script>

<div class="space-y-1.5">
	<div class="flex items-center justify-between gap-2">
		<label for={id} class="text-xs font-bold text-slate-700 dark:text-slate-300">{label}</label>
		{#if labelAside}
			<a href={labelAside.href} class="text-[11px] font-bold text-violet-600 hover:underline dark:text-violet-400">{labelAside.text}</a>
		{/if}
	</div>
	<div class="relative">
		{#if Icon}
			<Icon class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400 dark:text-slate-500" />
		{/if}
		<!-- svelte-ignore a11y_autofocus -->
		<input
			{id}
			name={id}
			bind:value
			type={isPassword && show ? 'text' : type}
			{placeholder}
			{autocomplete}
			{inputmode}
			{maxlength}
			{autofocus}
			aria-invalid={error ? 'true' : undefined}
			aria-describedby={describedBy}
			oninput={() => oninput?.()}
			class="w-full rounded-2xl border bg-slate-50 py-3 text-sm text-slate-900 placeholder-slate-400 transition-all focus:bg-white focus:outline-none focus:ring-2 dark:bg-white/[0.05] dark:text-white dark:placeholder-slate-500 {Icon ? 'pl-10' : 'pl-4'} {isPassword || valid ? 'pr-11' : 'pr-4'} {error
				? 'border-rose-400 focus:border-rose-500 focus:ring-rose-500/20'
				: 'border-slate-200 focus:border-violet-500 focus:ring-violet-500/20 dark:border-white/10'}"
		/>
		{#if isPassword}
			<button
				type="button"
				onclick={() => (show = !show)}
				class="absolute right-3 top-1/2 flex h-8 w-8 -translate-y-1/2 cursor-pointer items-center justify-center rounded-lg text-slate-400 transition-colors hover:text-slate-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-violet-500 dark:hover:text-slate-200"
				aria-label={show ? (i18n.isBangla ? 'পাসওয়ার্ড লুকান' : 'Hide password') : i18n.isBangla ? 'পাসওয়ার্ড দেখান' : 'Show password'}
				aria-pressed={show}
			>
				{#if show}<EyeOff class="h-4 w-4" aria-hidden="true" />{:else}<Eye class="h-4 w-4" aria-hidden="true" />{/if}
			</button>
		{:else if valid}
			<CheckCircle2 class="pointer-events-none absolute right-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-emerald-500" aria-hidden="true" />
		{/if}
	</div>
	{#if error}
		<p id="{id}-err" class="text-[11px] font-semibold text-rose-600" role="alert">{error}</p>
	{:else if hint}
		<p id="{id}-hint" class="text-[11px] text-slate-500 dark:text-slate-400">{hint}</p>
	{/if}
</div>
