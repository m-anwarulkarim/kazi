<script lang="ts">
	import { Camera, Mic } from 'lucide-svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { searchModal } from '$lib/stores/search-modal.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import VoiceGuidePopover from './voice-guide-popover.svelte';

	/**
	 * Voice + photo search buttons. Both hand over to the one global search (the navbar search), so every
	 * search bar on the site behaves exactly like it: same speech engine, same image analysis, same results.
	 * Hovering or focusing the mic displays the guided voice-ordering popover, which stays open while the
	 * cursor moves into the popover card and hides gracefully after a short delay on leave.
	 */
	let { class: className = '', buttonClass = '' }: { class?: string; buttonClass?: string } = $props();

	let showVoiceGuide = $state(false);
	let hideTimer: ReturnType<typeof setTimeout> | null = null;

	function openGuide() {
		if (hideTimer) {
			clearTimeout(hideTimer);
			hideTimer = null;
		}
		showVoiceGuide = true;
	}

	function scheduleHideGuide() {
		if (hideTimer) clearTimeout(hideTimer);
		hideTimer = setTimeout(() => {
			showVoiceGuide = false;
			hideTimer = null;
		}, 260);
	}

	function closeGuideNow() {
		if (hideTimer) {
			clearTimeout(hideTimer);
			hideTimer = null;
		}
		showVoiceGuide = false;
	}

	function triggerVoice() {
		closeGuideNow();
		searchModal.openWithVoice();
	}
</script>

<span class="inline-flex items-center gap-0.5 {className}">
	<span
		class="relative inline-flex"
		onmouseenter={openGuide}
		onmouseleave={scheduleHideGuide}
		onfocusin={openGuide}
		onfocusout={scheduleHideGuide}
	>
		<Button
			type="button"
			variant="ghost"
			size="icon-sm"
			class="rounded-full text-muted-foreground hover:text-primary {buttonClass}"
			onclick={triggerVoice}
			aria-label={t('voice_search')}
		>
			<Mic />
		</Button>
		{#if showVoiceGuide}
			<VoiceGuidePopover align="right" onstart={triggerVoice} onclose={closeGuideNow} />
		{/if}
	</span>
	<Button
		type="button"
		variant="ghost"
		size="icon-sm"
		class="rounded-full text-muted-foreground hover:text-primary {buttonClass}"
		onclick={() => searchModal.openWithImage()}
		title={t('search_image')}
		aria-label={t('search_image')}
	>
		<Camera />
	</Button>
</span>
