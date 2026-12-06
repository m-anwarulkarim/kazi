/**
 * Shared facts about the floating controls in the bottom corner, so the pieces that live in the
 * same corner (the button stack, the cart bar, toasts) can keep clear of each other.
 */
class FloatingUi {
	/** height in px of the bottom-right button stack (0 while it is empty) */
	stackHeight = $state(0);
	/** true while the floating cart bar is on screen, so the stack must sit above it on phones */
	cartDockVisible = $state(false);
}

export const floatingUi = new FloatingUi();
