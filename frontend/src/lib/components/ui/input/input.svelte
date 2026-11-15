<script lang="ts">
	import { cn, type WithElementRef } from "$lib/utils.js";
	import type { HTMLInputAttributes, HTMLInputTypeAttribute } from "svelte/elements";

	type InputType = Exclude<HTMLInputTypeAttribute, "file">;

	type Props = WithElementRef<
		Omit<HTMLInputAttributes, "type"> &
			({ type: "file"; files?: FileList | null } | { type?: InputType; files?: undefined })
	>;

	let {
		ref = $bindable(null),
		value = $bindable(),
		type,
		files = $bindable(),
		class: className,
		"data-slot": dataSlot = "input",
		...restProps
	}: Props = $props();
</script>

{#if type === "file"}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(
			"border border-slate-200/80 bg-slate-50/50 hover:bg-white focus:bg-white focus-visible:border-[#5B4DFF] focus-visible:ring-2 focus-visible:ring-[#5B4DFF]/15 text-slate-800 h-9 rounded-xl px-3 py-1 text-xs transition-colors file:h-6 file:text-xs file:font-medium md:text-xs w-full min-w-0 outline-none file:inline-flex file:border-0 file:bg-transparent placeholder:text-slate-400 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50",
			className
		)}
		type="file"
		bind:files
		bind:value
		{...restProps}
	/>
{:else}
	<input
		bind:this={ref}
		data-slot={dataSlot}
		class={cn(
			"border border-slate-200/80 bg-slate-50/50 hover:bg-white focus:bg-white focus-visible:border-[#5B4DFF] focus-visible:ring-2 focus-visible:ring-[#5B4DFF]/15 text-slate-800 h-9 rounded-xl px-3 py-1 text-xs transition-colors file:h-6 file:text-xs file:font-medium md:text-xs w-full min-w-0 outline-none file:inline-flex file:border-0 file:bg-transparent placeholder:text-slate-400 disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50",
			className
		)}
		{type}
		bind:value
		{...restProps}
	/>
{/if}
