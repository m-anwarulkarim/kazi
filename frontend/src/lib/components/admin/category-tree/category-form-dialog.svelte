<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Loader2, Save } from 'lucide-svelte';
	import * as Dialog from '$lib/components/ui/dialog/index.js';
	import * as Select from '$lib/components/ui/select/index.js';
	import * as Field from '$lib/components/ui/field/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import FormInputField from '$lib/components/shared/form-input-field.svelte';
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
		values.parent_id ? (parentOptions.find((o) => o.id === values.parent_id)?.label ?? '—') : isBn ? '— শীর্ষ স্তর —' : '— Top level —'
	);
	const title = $derived(
		mode === 'edit'
			? isBn ? `${entityLabel} এডিট` : `Edit ${entityLabel}`
			: values.parent_id
				? isBn ? 'নতুন সাব-ক্যাটাগরি' : 'New sub-category'
				: isBn ? `নতুন ${entityLabel}` : `New ${entityLabel}`
	);
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[92vh] max-w-xl overflow-y-auto">
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>
				{values.parent_id
					? isBn ? `"${parentLabel}"-এর নিচে যোগ হবে।` : `Will be added under "${parentLabel}".`
					: isBn ? 'শীর্ষ স্তরে যোগ হবে। প্যারেন্ট বেছে নিলে সাব-ক্যাটাগরি হবে।' : 'Added at the top level. Pick a parent to make it a sub-category.'}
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
				<Field.Label for="cat-parent">{isBn ? 'প্যারেন্ট ক্যাটাগরি' : 'Parent category'}</Field.Label>
				<Select.Root type="single" value={values.parent_id || ROOT} disabled={parentLocked} onValueChange={(v) => (values.parent_id = v === ROOT ? '' : v)}>
					<Select.Trigger id="cat-parent" class="w-full">{parentLabel}</Select.Trigger>
					<Select.Content class="max-h-72 overflow-y-auto">
						<Select.Item value={ROOT} label={isBn ? 'শীর্ষ স্তর' : 'Top level'}>{isBn ? '— শীর্ষ স্তর —' : '— Top level —'}</Select.Item>
						{#each parentOptions as o (o.id)}
							<Select.Item value={o.id} label={o.label}>{o.label}</Select.Item>
						{/each}
					</Select.Content>
				</Select.Root>
				<Field.Description>
					{isBn ? 'যেকোনো গভীরতা পর্যন্ত সাব-ক্যাটাগরি বানানো যায়।' : 'Sub-categories can go as deep as you need.'}
				</Field.Description>
			</Field.Field>

			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<FormInputField id="cat-name" label={isBn ? 'নাম (ইংরেজি)' : 'Name (English)'} bind:value={values.name} error={errors.name} required />
				<FormInputField id="cat-name-bn" label={isBn ? 'নাম (বাংলা)' : 'Name (Bangla)'} bind:value={values.name_bn} error={errors.name_bn} />
			</div>

			{#if showSlug}
				<FormInputField
					id="cat-slug"
					label={isBn ? 'স্লাগ' : 'Slug'}
					bind:value={values.slug}
					error={errors.slug}
					description={isBn ? 'ফাঁকা রাখলে নাম থেকে নিজে বানানো হবে।' : 'Leave empty to build it from the name.'}
				/>
			{/if}

			{@render extra?.()}

			<ImageUploadField id="cat-icon" label={isBn ? 'আইকন / ছবি' : 'Icon / image'} bind:value={values.icon_url} error={errors.icon_url} {isBn} />

			<div class="grid grid-cols-1 items-end gap-4 sm:grid-cols-2">
				<Field.Field data-invalid={errors.sort_order ? 'true' : undefined}>
					<Field.Label for="cat-sort">{isBn ? 'ক্রম' : 'Order'}</Field.Label>
					<Input id="cat-sort" type="number" min="0" step="1" bind:value={values.sort_order} aria-invalid={errors.sort_order ? 'true' : undefined} />
					{#if errors.sort_order}<Field.Error id="cat-sort-err" errors={[{ message: errors.sort_order }]} />{/if}
				</Field.Field>
				<div class="flex h-9 items-center gap-3">
					<Switch id="cat-active" checked={values.is_active} onCheckedChange={(v) => (values.is_active = v)} />
					<label for="cat-active" class="text-sm font-medium">{isBn ? 'সক্রিয়' : 'Active'}</label>
				</div>
			</div>

			<Dialog.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)} disabled={saving}>{isBn ? 'বাতিল' : 'Cancel'}</Button>
				<Button type="submit" disabled={saving}>
					{#if saving}<Loader2 class="animate-spin" />{:else}<Save />{/if}
					<span>{mode === 'edit' ? (isBn ? 'আপডেট করুন' : 'Save changes') : isBn ? 'তৈরি করুন' : 'Create'}</span>
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
