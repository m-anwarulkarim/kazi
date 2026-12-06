<script lang="ts">
	import { onMount } from 'svelte';
	import { getPublicSettings } from '$lib/utils/public-settings';
	import { MessageCircle } from 'lucide-svelte';
	import { floatingSlot } from '$lib/actions/floating-slot';

	let visible = $state(false);
	let href = $state('');
	let position = $state<'bottom-right' | 'bottom-left'>('bottom-right');

	onMount(async () => {
		try {
			const data = await getPublicSettings();
			if (!data) return;

			const chat = (data['chat'] as Record<string, any>) || {};
			const enabled = chat.whatsapp_enabled !== false && Boolean(chat.whatsapp_enabled);
			const number = String(chat.whatsapp_number || '').trim();
			if (!enabled || !number) return;

			const digits = number.replace(/[^\d]/g, '');
			if (!digits) return;

			const greeting = String(chat.greeting_message || '').trim();
			href = `https://wa.me/${digits}${greeting ? `?text=${encodeURIComponent(greeting)}` : ''}`;
			position = chat.widget_position === 'bottom-left' ? 'bottom-left' : 'bottom-right';
			visible = true;
		} catch {
			// fail closed — never show a broken/misconfigured widget
		}
	});
</script>

{#if visible && href}
	<a
		{href}
		target="_blank"
		rel="noopener noreferrer"
		aria-label="WhatsApp সাপোর্টে চ্যাট করুন"
		use:floatingSlot={{ order: 30, enabled: position !== 'bottom-left' }}
		class="{position === 'bottom-left' ? 'fixed bottom-6 left-6 z-50' : 'relative'} w-14 h-14 rounded-full bg-[#25D366] text-white shadow-lg shadow-black/20 flex items-center justify-center hover:scale-105 active:scale-95 transition-transform"
	>
		<MessageCircle class="w-7 h-7" />
	</a>
{/if}
