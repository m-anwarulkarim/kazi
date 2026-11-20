/**
 * Shared 1-second reactive clock for timers (waiting minutes, auto-cancel countdown, "updated 5s ago").
 * One interval for the whole portal: components call `clock.retain()` in onMount and the returned
 * function in cleanup; the interval runs only while at least one consumer is mounted.
 * Read `clock.now` (epoch ms) inside `$derived`/templates to get reactive updates.
 */
class Clock {
	now = $state(Date.now());
	private users = 0;
	private timer: ReturnType<typeof setInterval> | null = null;

	retain(): () => void {
		this.users++;
		this.now = Date.now();
		if (!this.timer && typeof window !== 'undefined') {
			this.timer = setInterval(() => (this.now = Date.now()), 1000);
		}
		let released = false;
		return () => {
			if (released) return;
			released = true;
			this.users = Math.max(0, this.users - 1);
			if (this.users === 0 && this.timer) {
				clearInterval(this.timer);
				this.timer = null;
			}
		};
	}
}

export const clock = new Clock();
