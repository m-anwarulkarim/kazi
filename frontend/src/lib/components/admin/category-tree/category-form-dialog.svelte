<script lang="ts">
	import { t } from '$lib/i18n/index.svelte.js';
	import type { Snippet } from 'svelte';
	import { Loader2, Save } from 'lucide-svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import * as Field from '$lib/components/ui/field/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import FormInputField from '$lib/components/shared/form-input-field.svelte';
	import AiCatalogAssistButton from '$lib/components/shared/AiCatalogAssistButton.svelte';
	import { country } from '$lib/stores/country.svelte';
	import ImageUploadField from './image-upload-field.svelte';
	import type { FormErrors } from '$lib/validation/zod-form';
	import type { CategoryFormValues, ParentOption } from './types';

	/**
	 * Create / edit form for any category. Opening it from a row's "Sub" button pre-selects that row as the
	 * parent, so adding a sub-category at any depth is one click. Fields before the parent (for example the
	 * store a menu category belongs to) go in the `top` snippet, extra fields after the name in `extra`.
	 */
	let {
		open = $bindable(false),
		mode,
		values = $bindable(),
		errors = {},
		parentOptions,
		parentLocked = false,
		saving = false,
		isBn = false,
		entityLabel,
		showSlug = true,
		top,
		extra,
		onsubmit
	}: {
		open?: boolean;
		mode: 'create' | 'edit';
		values: CategoryFormValues;
		errors?: FormErrors;
		parentOptions: ParentOption[];
		parentLocked?: boolean;
		saving?: boolean;
		isBn?: boolean;
		entityLabel: string;
		showSlug?: boolean;
		top?: Snippet;
		extra?: Snippet;
		onsubmit: () => void;
	} = $props();

	const ROOT = '__root';
	const parentLabel = $derived(
		values.parent_id ? (parentOptions.find((o) => o.id === values.parent_id)?.label ?? '—') : t('ui_top_level')
	);
	const title = $derived(
		mode === 'edit'
			? t('ui_edit', { p0: entityLabel })
			: values.parent_id
				? t('ui_new_sub_category')
				: t('ui_new_3', { p0: entityLabel })
	);
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[92vh] max-w-xl overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>
				{values.parent_id
					? t('ui_will_be_added_under', { p0: parentLabel })
					: t('ui_added_at_the_top_level_pick_a_parent_to_ma')}
			</Dialog.Description>
		</Dialog.Header>

		<form
			novalidate
			class="space-y-4"
			onsubmit={(e) => {
				e.preventDefault();
				onsubmit();
			}}
		>
			{@render top?.()}

			<Field.Field>
				<Field.Label for="cat-parent">{t('ui_parent_category')}</Field.Label>
				<Select.Root type="single" value={values.parent_id || ROOT} disabled={parentLocked} onValueChange={(v) => (values.parent_id = v === ROOT ? '' : v)}>
					<Select.Trigger id="cat-parent" class="w-full">{parentLabel}</Select.Trigger>
					<Select.Content class="max-h-72 overflow-y-auto">
						<Select.Item value={ROOT} label={t('ui_top_level_2')}>{t('ui_top_level')}</Select.Item>
						{#each parentOptions as o (o.id)}
							<Select.Item value={o.id} label={o.label}>{o.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<Field.Description>
					{t('ui_sub_categories_can_go_as_deep_as_you_need')}
				</Field.Description>
			</Field.Field>

			<div class="space-y-2">
				<div class="flex justify-end">
					<AiCatalogAssistButton
						entityType="category"
						currentTitle={values.name}
						imageUrl={values.icon_url}
						countryCode={country.code}
						onApply={(res) => {
							values.name = res.title;
						}}
					/>
				</div>
				<FormInputField id="cat-name" label="Name" bind:value={values.name} error={errors.name} required />
			</div>

			{#if showSlug}
				<FormInputField
					id="cat-slug"
					label={t('p4_slug')}
					bind:value={values.slug}
					error={errors.slug}
					description={t('ui_leave_empty_to_build_it_from_the_name')}
				/>
			{/if}

			{@render extra?.()}

			<ImageUploadField id="cat-icon" label={t('ui_icon_image')} bind:value={values.icon_url} error={errors.icon_url} {isBn} />

			<div class="grid grid-cols-1 items-end gap-4 sm:grid-cols-2">
				<Field.Field data-invalid={errors.sort_order ? 'true' : undefined}>
					<Field.Label for="cat-sort">{t('ui_order')}</Field.Label>
					<Input id="cat-sort" type="number" min="0" step="1" bind:value={values.sort_order} aria-invalid={errors.sort_order ? 'true' : undefined} />
					{#if errors.sort_order}<Field.Error id="cat-sort-err" errors={[{ message: errors.sort_order }]} />{/if}
				</Field.Field>
				<div class="flex h-9 items-center gap-3">
					<Switch id="cat-active" checked={values.is_active} onCheckedChange={(v) => (values.is_active = v)} />
					<label for="cat-active" class="text-sm font-medium">{t('active')}</label>
				</div>
			</div>

			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)} disabled={saving}>{t('p4_cancel')}</Button>
				<Button type="submit" disabled={saving}>
					{#if saving}<Loader2 class="animate-spin" />{:else}<Save />{/if}
					<span>{mode === 'edit' ? (t('ui_save_changes')) : t('ui_create')}</span>
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
