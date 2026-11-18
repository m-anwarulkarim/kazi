<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { MessageCircle } from 'lucide-svelte';

	let visible = $state(false);
	let href = $state('');
	let position = $state<'bottom-right' | 'bottom-left'>('bottom-right');

	onMount(async () => {
		try {
			const res = await api.get<Record<string, Record<string, any>>>('/settings/public');
			if (!res.success || !res.data) return;

			const chat = res.data['chat'] || {};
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
		class="fixed {position === 'bottom-left' ? 'bottom-6 left-6' : 'bottom-6 right-6'} z-50 w-14 h-14 rounded-full bg-[#25D366] text-white shadow-lg shadow-black/20 flex items-center justify-center hover:scale-105 active:scale-95 transition-transform"
	>
		<MessageCircle class="w-7 h-7" />
	</a>
{/if}
