<script lang="ts">
	import { cn, type WithElementRef } from "$lib/utils.js";
	import type { HTMLAttributes } from "svelte/elements";

	let {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLTableRowElement>> = $props();
</script>

<tr
	bind:this={ref}
	data-slot="table-row"
	class={cn("hover:bg-slate-50/70 data-[state=selected]:bg-slate-100 border-b border-slate-100 transition-colors has-aria-expanded:bg-slate-50/50", className)}
	{...restProps}
>
	{@render children?.()}
</tr>
