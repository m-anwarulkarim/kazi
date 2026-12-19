/** Open/closed state of the slide-in mini-cart (<CartSidebar />), shared across the app. */
class CartDrawerStore {
	open = $state(false);

	openCart() {
		this.open = true;
	}

	closeCart() {
		this.open = false;
	}
}

export const cartDrawer = new CartDrawerStore();
