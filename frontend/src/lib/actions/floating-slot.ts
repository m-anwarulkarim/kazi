/** id of the one element that owns the bottom-right corner (see floating-stack.svelte) */
export const FLOATING_STACK_ID = 'kazi-float-stack';

export interface FloatingSlotOptions {
	/** lower numbers sit lower on the screen; the first one is closest to the corner */
	order?: number;
	/** false keeps the element where it is (for example a chat bubble set to the left side) */
	enabled?: boolean;
}

/**
 * Places an element into the shared floating stack instead of letting it float on its own.
 * The element keeps living in its own component (state, events and cleanup stay there); only its
 * place on the screen is handed to the stack, which lines everything up without overlaps.
 *
 * The element must not use `position: fixed` itself.
 */
export function floatingSlot(node: HTMLElement, options: FloatingSlotOptions = {}) {
	let observer: MutationObserver | null = null;

	const place = (o: FloatingSlotOptions) => {
		node.style.order = String(o.order ?? 0);
	};

	const attach = (): boolean => {
		const host = document.getElementById(FLOATING_STACK_ID);
		if (!host) return false;
		host.appendChild(node);
		return true;
	};

	place(options);

	if (options.enabled !== false && !attach()) {
		// the stack is not in the page yet (layout still mounting): move in as soon as it appears
		observer = new MutationObserver(() => {
			if (attach()) {
				observer?.disconnect();
				observer = null;
			}
		});
		observer.observe(document.body, { childList: true, subtree: true });
	}

	return {
		update(next: FloatingSlotOptions) {
			place(next);
		},
		destroy() {
			observer?.disconnect();
			node.remove();
		}
	};
}
