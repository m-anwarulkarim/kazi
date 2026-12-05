<script lang="ts">
	import * as Field from '$lib/components/ui/field/index.js';
	import { Input } from '$lib/components/ui/input/index.js';

	/**
	 * The one text field for forms: shadcn Field + Label + Input + error, with the accessibility wiring
	 * (id, aria-invalid, aria-describedby) done once. Pair it with parseForm() from $lib/validation/zod-form.
	 */
	let {
		id,
		label,
		value = $bindable(''),
		error = '',
		description = '',
		required = false,
		type = 'text',
		placeholder = '',
		autocomplete = undefined,
		inputmode = undefined,
		maxlength = undefined,
		disabled = false,
		oninput = undefined,
		class: className = '',
		inputClass = ''
	}: {
		id: string;
		label: string;
		value?: string;
		error?: string;
		description?: string;
		required?: boolean;
		type?: string;
		placeholder?: string;
		autocomplete?: 'off' | 'on' | 'name' | 'email' | 'tel' | 'street-address' | 'organization' | 'username' | 'new-password' | 'current-password' | 'one-time-code' | 'postal-code' | 'country' | 'url';
		inputmode?: 'text' | 'numeric' | 'decimal' | 'tel' | 'email' | 'url' | 'search';
		maxlength?: number;
		disabled?: boolean;
		oninput?: (e: Event) => void;
		class?: string;
		inputClass?: string;
	} = $props();

	const describedBy = $derived([description ? `${id}-desc` : '', error ? `${id}-err` : ''].filter(Boolean).join(' ') || undefined);
</script>

<Field.Field class={className} data-invalid={error ? 'true' : undefined}>
	<Field.Label for={id}>{label}{#if required}<span class="text-destructive" aria-hidden="true"> *</span>{/if}</Field.Label>
	<Input {id} bind:value aria-required={required ? 'true' : undefined} aria-invalid={error ? 'true' : undefined} aria-describedby={describedBy} class={inputClass} {type} {placeholder} {autocomplete} {inputmode} {maxlength} {disabled} {oninput} />
	{#if description && !error}<Field.Description id="{id}-desc">{description}</Field.Description>{/if}
	{#if error}<Field.Error id="{id}-err" errors={[{ message: error }]} />{/if}
</Field.Field>
