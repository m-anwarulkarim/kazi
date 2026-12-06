<script lang="ts">
	import { FLOATING_STACK_ID } from '$lib/actions/floating-slot';
	import { floatingUi } from '$lib/stores/floating-ui.svelte';

	/**
	 * The one owner of the bottom-right corner. The AI assistant, support chat, SOS, app-download pill and
	 * notification prompt all live inside it (see the floatingSlot action), stacked bottom to top by their
	 * `order`, so no floating control can ever sit on top of another.
	 *
	 * On phones it rises above the bottom navigation bar, and above the cart bar when that is showing.
	 * It reports its own height so toasts can appear above it instead of covering it.
	 */
	let height = $state(0);

	$effect(() => {
		floatingUi.stackHeight = height;
		return () => {
			floatingUi.stackHeight = 0;
		};
	});
</script>

<div
	id={FLOATING_STACK_ID}
	bind:clientHeight={height}
	class="fixed right-4 z-40 flex flex-col-reverse items-end gap-3 pointer-events-none print:hidden sm:right-5 lg:right-6 lg:bottom-6 [&>*]:pointer-events-auto
		{floatingUi.cartDockVisible ? 'bottom-[calc(134px+env(safe-area-inset-bottom))]' : 'bottom-[calc(5rem+env(safe-area-inset-bottom))]'}"
></div>
