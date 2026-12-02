<script lang="ts">
	import { Switch as SwitchPrimitive } from "bits-ui";
	import { Check, X } from "lucide-svelte";
	import { cn, type WithoutChildrenOrChild } from "$lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		checked = $bindable(false),
		size = "default",
		...restProps
	}: WithoutChildrenOrChild<SwitchPrimitive.RootProps> & {
		size?: "sm" | "default";
	} = $props();
</script>

<SwitchPrimitive.Root
	bind:ref
	bind:checked
	data-slot="switch"
	data-size={size}
	class={cn(
		"data-[state=checked]:bg-gradient-to-b data-[state=checked]:from-emerald-400 data-[state=checked]:to-emerald-600 data-[state=unchecked]:bg-gradient-to-b data-[state=unchecked]:from-slate-200 data-[state=unchecked]:to-slate-300 dark:data-[state=unchecked]:from-slate-600 dark:data-[state=unchecked]:to-slate-700 focus-visible:border-ring focus-visible:ring-ring/50 shrink-0 rounded-full border border-black/5 dark:border-white/10 ring-1 ring-inset ring-black/10 dark:ring-white/5 data-[size=default]:h-6 data-[size=default]:w-11 data-[size=sm]:h-5 data-[size=sm]:w-9 peer group/switch relative inline-flex items-center transition-colors outline-none cursor-pointer data-disabled:cursor-not-allowed data-disabled:opacity-50 shadow-inner",
		className
	)}
	{...restProps}
>
	<SwitchPrimitive.Thumb
		data-slot="switch-thumb"
		class={cn(
			"bg-gradient-to-b from-white to-slate-100 rounded-full group-data-[size=default]/switch:size-5 group-data-[size=sm]/switch:size-4 group-data-[size=default]/switch:data-[state=checked]:translate-x-5 group-data-[size=sm]/switch:data-[state=checked]:translate-x-4 group-data-[size=default]/switch:data-[state=unchecked]:translate-x-0.5 pointer-events-none flex items-center justify-center ring-1 ring-black/5 shadow-[0_1px_2px_rgba(0,0,0,0.3),0_1px_1px_rgba(0,0,0,0.15)] transition-transform"
		)}
	>
		{#if checked}
			<Check class="group-data-[size=sm]/switch:size-2.5 size-3 text-emerald-600 stroke-[3]" />
		{:else}
			<X class="group-data-[size=sm]/switch:size-2.5 size-3 text-slate-400 stroke-[2.5]" />
		{/if}
	</SwitchPrimitive.Thumb>
</SwitchPrimitive.Root>
