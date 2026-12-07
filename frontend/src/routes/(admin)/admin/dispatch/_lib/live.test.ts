import { describe, expect, it } from 'vitest';
import { isDispatchChange } from './live';

describe('isDispatchChange', () => {
	it('accepts only the board-changed frame', () => {
		expect(isDispatchChange('{"type":"dispatch_changed"}')).toBe(true);
		expect(isDispatchChange('{"type":"badge_update"}')).toBe(false);
		expect(isDispatchChange('not json')).toBe(false);
		expect(isDispatchChange(null)).toBe(false);
	});
});
