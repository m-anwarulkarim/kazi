<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { cn } from '$lib/utils.js';
	import { CheckCircle2, Loader2, Sparkles } from 'lucide-svelte';

	type SpellingMode = 'on_demand' | 'auto_on_save_unknown' | 'local_only';

	let mode = $state<SpellingMode>('on_demand');
	let autoRegisterMaster = $state(true);
	let saving = $state(false);
	let loaded = $state(false);

	onMount(async () => {
		try {
			const res = await api.get<Record<string, any>>('/admin/system-settings/catalog');
			if (res.success && res.data) {
				const rawMode = String(res.data.spelling_ai_mode || 'on_demand').replace(/^"|"$/g, '');
				if (rawMode === 'on_demand' || rawMode === 'auto_on_save_unknown' || rawMode === 'local_only') {
					mode = rawMode;
				}
				if (res.data.auto_register_canonical_master !== undefined) {
					autoRegisterMaster = String(res.data.auto_register_canonical_master) !== 'false';
				}
			}
		} catch {
			// keep defaults
		} finally {
			loaded = true;
		}
	});

	async function save(nextMode = mode, nextAutoReg = autoRegisterMaster) {
		saving = true;
		try {
			const res = await api.put('/admin/system-settings/catalog', {
				spelling_ai_mode: nextMode,
				auto_register_canonical_master: nextAutoReg
			});
			if (res.success) {
				mode = nextMode;
				autoRegisterMaster = nextAutoReg;
				toast.success('Spelling Guard policy updated!');
			} else {
				toast.error(res.error || 'Could not save policy');
			}
		} catch (e: any) {
			toast.error(e?.message || 'Could not save policy');
		} finally {
			saving = false;
		}
	}

	const MODES: Array<{ id: SpellingMode; title: string; desc: string }> = [
		{
			id: 'on_demand',
			title: 'On-Demand Button + Free Fuzzy DB (Default)',
			desc: '0 auto AI tokens while typing. Uses free pg_trgm + permanent cache; AI runs only when clicking Check Spelling.'
		},
		{
			id: 'auto_on_save_unknown',
			title: 'Auto-Verify Unknown on Save',
			desc: 'Verifies brand-new uncached item spellings via AI when saving, then caches permanently.'
		},
		{
			id: 'local_only',
			title: 'Local Dictionary Only (0 AI Tokens)',
			desc: 'Strictly uses PostgreSQL Master Dictionary & spelling cache without calling external LLM.'
		}
	];
</script>

<div class="rounded-2xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 p-4 space-y-3">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<div class="flex items-center gap-2">
			<Sparkles class="w-4 h-4 text-indigo-600 dark:text-indigo-400" />
			<h3 class="text-sm font-bold text-slate-900 dark:text-white">Universal AI Spelling Guard Policy</h3>
		</div>
		<div class="flex items-center gap-3">
			{#if saving || !loaded}
				<span class="inline-flex items-center gap-1 text-xs text-slate-500">
					<Loader2 class="w-3.5 h-3.5 animate-spin" /> {saving ? 'Saving...' : 'Loading...'}
				</span>
			{/if}
			<div class="inline-flex items-center gap-2 text-xs font-semibold text-slate-700 dark:text-slate-200">
				<Switch
					size="sm"
					checked={autoRegisterMaster}
					disabled={saving}
					onCheckedChange={(val) => save(mode, val)}
				/>
				<span>Auto-register verified canonical names into Master</span>
			</div>
		</div>
	</div>

	<div class="grid grid-cols-1 md:grid-cols-3 gap-2.5">
		{#each MODES as opt (opt.id)}
			<Button
				type="button"
				variant="outline"
				disabled={saving}
				onclick={() => save(opt.id, autoRegisterMaster)}
				class={cn(
					'h-auto w-full flex-col items-start justify-start text-left whitespace-normal p-3 rounded-xl border transition-all cursor-pointer',
					mode === opt.id
						? 'border-emerald-500 bg-emerald-50/70 dark:bg-emerald-950/40 ring-2 ring-emerald-500/20 hover:bg-emerald-50/80'
						: 'border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700'
				)}
			>
				<div class="flex w-full items-center justify-between gap-1.5 mb-0.5">
					<span class="text-xs font-bold text-slate-900 dark:text-white">{opt.title}</span>
					{#if mode === opt.id}
						<CheckCircle2 class="w-3.5 h-3.5 text-emerald-600 dark:text-emerald-400 shrink-0" />
					{/if}
				</div>
				<p class="text-[11px] font-normal text-slate-500 dark:text-slate-400 leading-snug">{opt.desc}</p>
			</Button>
		{/each}
	</div>
</div>
