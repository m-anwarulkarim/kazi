import type { z } from 'zod';

/** Field name -> first error message. Nested paths are joined with dots (address.line1). */
export type FormErrors = Record<string, string>;

export type ParseResult<S extends z.ZodType> =
	| { ok: true; data: z.infer<S>; errors: Record<string, never> }
	| { ok: false; data: null; errors: FormErrors };

/**
 * Validates form values with a Zod schema and returns one message per field, ready to hand to the
 * shared <FormInputField error=...>. The first issue of each field wins, so people fix one thing at a time.
 */
export function parseForm<S extends z.ZodType>(schema: S, values: unknown): ParseResult<S> {
	const res = schema.safeParse(values);
	if (res.success) return { ok: true, data: res.data, errors: {} };
	const errors: FormErrors = {};
	for (const issue of res.error.issues) {
		const key = issue.path.map(String).join('.') || '_form';
		if (!(key in errors)) errors[key] = issue.message;
	}
	return { ok: false, data: null, errors };
}

/** The id of the first invalid field, in the order the schema lists them, so the form can focus it. */
export function firstInvalid(order: string[], errors: FormErrors): string | undefined {
	return order.find((k) => errors[k]);
}
