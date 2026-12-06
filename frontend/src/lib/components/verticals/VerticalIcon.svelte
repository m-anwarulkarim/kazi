<script lang="ts">
	import {
		Wrench,
		Sparkles,
		Shirt,
		Stethoscope,
		Plane,
		Bus,
		Film,
		HeartHandshake,
		Layers
	} from 'lucide-svelte';

	let { slug = '', class: className = 'w-5 h-5' }: { slug?: string; class?: string } = $props();

	const ICON_MAP: Record<string, any> = {
		home: Wrench,
		beauty: Sparkles,
		laundry: Shirt,
		telehealth: Stethoscope,
		travel: Plane,
		transport: Bus,
		events: Film,
		charity: HeartHandshake
	};

	let IconComp = $derived(ICON_MAP[slug] || Layers);
</script>

<IconComp class={className} aria-hidden="true" />
