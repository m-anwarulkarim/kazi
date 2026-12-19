<script lang="ts">
	import { Checkbox } from '$lib/components/ui/checkbox/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ADMIN_PERMISSION_MODULES, type AdminPermissionModule } from '$lib/rbac/admin-permissions';
	import { hasPermission } from '$lib/rbac/matcher';
	import { auth } from '$lib/stores/auth.svelte';
	import { t } from '$lib/i18n/index.svelte.js';
	import { setMenuAccess } from './access';
	import { moduleLabel } from './labels';

	interface Props {
		/** Direct permissions of this admin. */
		selected: string[];
		/** Permissions coming from assigned role templates: shown ticked, changed via the role. */
		inherited: string[];
		onchange: (next: string[]) => void;
	}

	let { selected, inherited, onchange }: Props = $props();

	const canGrant = (mod: AdminPermissionModule) =>
		auth.isSuperUser || (mod.key !== 'admin.roles' && auth.hasPermission(`${mod.key}.view`));

	let checkedCount = $derived(
		ADMIN_PERMISSION_MODULES.filter((m) => hasPermission([...selected, ...inherited], `${m.key}.view`)).length
	);

	function setAll(on: boolean) {
		onchange(
			ADMIN_PERMISSION_MODULES.filter(canGrant).reduce((next, m) => setMenuAccess(next, m, on), selected)
		);
	}
</script>

<fieldset class="rounded-2xl border border-border bg-muted p-4">
	<legend class="sr-only">{t('adm_team_menu_access')}</legend>
	<div class="flex flex-wrap items-start justify-between gap-3">
		<div>
			<p class="text-sm font-bold text-foreground" aria-hidden="true">{t('adm_team_menu_access')}</p>
			<p class="text-xs text-muted-foreground">{t('adm_team_menu_access_help')}</p>
		</div>
		<div class="flex gap-2">
			<Button type="button" variant="outline" size="sm" class="cursor-pointer text-primary" onclick={() => setAll(true)}>
				{t('adm_team_select_all')}
			</Button>
			<Button type="button" variant="outline" size="sm" class="cursor-pointer" onclick={() => setAll(false)}>
				{t('adm_team_clear_all')}
			</Button>
		</div>
	</div>

	<div class="mt-3 grid max-h-72 grid-cols-1 gap-2 overflow-y-auto p-0.5 sm:grid-cols-2 lg:grid-cols-3">
		{#each ADMIN_PERMISSION_MODULES as mod (mod.key)}
			{@const direct = hasPermission(selected, `${mod.key}.view`)}
			{@const fromRole = hasPermission(inherited, `${mod.key}.view`)}
			{@const on = direct || fromRole}
			<label
				class={[
					'flex items-start gap-2.5 rounded-xl border p-3 transition-colors focus-within:ring-2 focus-within:ring-ring',
					on ? 'border-primary/50 bg-primary/10' : 'border-border bg-card hover:border-primary/30',
					!canGrant(mod) || fromRole ? 'cursor-not-allowed' : 'cursor-pointer'
				]}
			>
				<Checkbox
					checked={on}
					disabled={!canGrant(mod) || fromRole}
					onCheckedChange={(value) => onchange(setMenuAccess(selected, mod, value === true))}
				/>
				<span class="min-w-0">
					<span class="block text-xs font-bold text-foreground">{moduleLabel(mod)}</span>
					<span class="block font-mono text-[10px] text-muted-foreground">
						{fromRole ? t('adm_team_from_role') : mod.key}
					</span>
				</span>
			</label>
		{/each}
	</div>
	<p class="mt-3 text-xs font-bold text-primary" aria-live="polite">{t('adm_team_selected_count', { n: checkedCount })}</p>
</fieldset>
