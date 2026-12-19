import { describe, expect, it, vi } from 'vitest';
import { createRevalidator, type Snapshot } from './revalidate';

function setup(initial = 'v1') {
	let clock = 100_000;
	let known = initial;
	let busy = false;
	const apply = vi.fn();
	const read = vi.fn(async (): Promise<Snapshot | null> => ({ signature: 'v2', apply }));
	const check = createRevalidator({
		minGapMs: 15_000,
		now: () => clock,
		canRun: () => !busy,
		read,
		knownSignature: () => known
	});
	return {
		check,
		read,
		apply,
		advance: (ms: number) => (clock += ms),
		setKnown: (v: string) => (known = v),
		setBusy: (v: boolean) => (busy = v)
	};
}

describe('createRevalidator', () => {
	it('applies data that differs from what the page shows', async () => {
		const sim = setup();
		expect(await sim.check()).toBe(true);
		expect(sim.apply).toHaveBeenCalledTimes(1);
	});

	it('does nothing when the data is the same', async () => {
		const sim = setup('v2');
		expect(await sim.check()).toBe(false);
		expect(sim.apply).not.toHaveBeenCalled();
	});

	it('checks at most once per interval', async () => {
		const sim = setup();
		await sim.check();
		sim.setKnown('v2');
		await sim.check();
		expect(sim.read).toHaveBeenCalledTimes(1);
		sim.advance(15_000);
		await sim.check();
		expect(sim.read).toHaveBeenCalledTimes(2);
	});

	it('does not start a second read while one is running', async () => {
		const sim = setup();
		await Promise.all([sim.check(), sim.check()]);
		expect(sim.read).toHaveBeenCalledTimes(1);
	});

	it('stays out of the way while the page is loading or saving', async () => {
		const sim = setup();
		sim.setBusy(true);
		expect(await sim.check()).toBe(false);
		expect(sim.read).not.toHaveBeenCalled();
	});

	it('drops its answer when the page became busy during the read', async () => {
		const sim = setup();
		sim.read.mockImplementationOnce(async () => {
			sim.setBusy(true);
			return { signature: 'v2', apply: sim.apply };
		});
		expect(await sim.check()).toBe(false);
		expect(sim.apply).not.toHaveBeenCalled();
	});

	it('ignores a failed read and tries again next time', async () => {
		const sim = setup();
		sim.read.mockRejectedValueOnce(new Error('offline'));
		expect(await sim.check()).toBe(false);
		expect(await sim.check()).toBe(true);
	});
});
