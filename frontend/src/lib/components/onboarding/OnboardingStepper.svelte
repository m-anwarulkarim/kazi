<script lang="ts">
	import { CheckCircle2, XCircle } from 'lucide-svelte';

	export interface Step {
		id: string;
		label: string;
		state: 'done' | 'current' | 'todo' | 'failed';
	}

	interface Props {
		steps: Step[];
		ariaLabel: string;
	}

	let { steps, ariaLabel }: Props = $props();

	const circle = {
		done: 'bg-emerald-500 text-white shadow-emerald-500/30',
		current: 'bg-[#5B4DFF] text-white shadow-[#5B4DFF]/40 ring-4 ring-[#5B4DFF]/15',
		failed: 'bg-rose-500 text-white shadow-rose-500/30',
		todo: 'bg-slate-200 text-slate-500'
	} as const;
	const text = {
		done: 'text-emerald-700',
		current: 'text-[#5B4DFF]',
		failed: 'text-rose-600',
		todo: 'text-slate-400'
	} as const;
</script>

<ol class="flex items-start" aria-label={ariaLabel}>
	{#each steps as step, i (step.id)}
		<li class="flex flex-1 flex-col items-center text-center" aria-current={step.state === 'current' ? 'step' : undefined}>
			<div class="flex w-full items-center">
				<span class="h-0.5 flex-1 {i === 0 ? 'opacity-0' : steps[i - 1].state === 'done' ? 'bg-emerald-400' : 'bg-slate-200'}"></span>
				<span class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-sm font-black shadow-md transition-all {circle[step.state]}">
					{#if step.state === 'done'}
						<CheckCircle2 class="h-5 w-5" aria-hidden="true" />
					{:else if step.state === 'failed'}
						<XCircle class="h-5 w-5" aria-hidden="true" />
					{:else}
						{i + 1}
					{/if}
				</span>
				<span class="h-0.5 flex-1 {i === steps.length - 1 ? 'opacity-0' : step.state === 'done' ? 'bg-emerald-400' : 'bg-slate-200'}"></span>
			</div>
			<span class="mt-2 max-w-full px-1 text-[11px] font-bold leading-tight sm:text-xs {text[step.state]}">{step.label}</span>
		</li>
	{/each}
</ol>
