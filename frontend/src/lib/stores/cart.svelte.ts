import { pixel } from '$lib/utils/pixel';

export interface CartAddon {
	id: string;
	name: string;
	price: number;
}

export interface CartItem {
	id: string; // hash of menuItemId + addons
	menuItemId: string;
	name: string;
	price: number;
	quantity: number;
	addons: CartAddon[];
}

class CartStore {
	restaurantId = $state<string | null>(null);
	restaurantName = $state<string>('');
	items = $state<CartItem[]>([]);
	deliveryFee = $state<number>(30);
	platformFee = $state<number>(5);
	discountAmount = $state<number>(0);
	couponCode = $state<string>('');

	constructor() {
		if (typeof window !== 'undefined') {
			const saved = localStorage.getItem('kazi_cart');
			if (saved) {
				try {
					const data = JSON.parse(saved);
					this.restaurantId = data.restaurantId;
					this.restaurantName = data.restaurantName;
					this.items = data.items || [];
					this.deliveryFee = data.deliveryFee ?? 30;
					this.platformFee = data.platformFee ?? 5;
					this.discountAmount = data.discountAmount ?? 0;
					this.couponCode = data.couponCode || '';
				} catch (e) {
					console.error('Failed to parse saved cart', e);
				}
			}
		}
	}

	private persist() {
		if (typeof window !== 'undefined') {
			localStorage.setItem(
				'kazi_cart',
				JSON.stringify({
					restaurantId: this.restaurantId,
					restaurantName: this.restaurantName,
					items: this.items,
					deliveryFee: this.deliveryFee,
					platformFee: this.platformFee,
					discountAmount: this.discountAmount,
					couponCode: this.couponCode
				})
			);
		}
	}

	get itemsTotal(): number {
		return this.items.reduce((sum, item) => {
			const addonTotal = item.addons.reduce((a, b) => a + b.price, 0);
			return sum + (item.price + addonTotal) * item.quantity;
		}, 0);
	}

	get grandTotal(): number {
		const total = this.itemsTotal + this.deliveryFee + this.platformFee - this.discountAmount;
		return total > 0 ? total : 0;
	}

	get totalCount(): number {
		return this.items.reduce((sum, item) => sum + item.quantity, 0);
	}

	addItem(
		restId: string,
		restName: string,
		item: { id: string; name: string; price: number },
		quantity: number = 1,
		addons: CartAddon[] = []
	): boolean {
		// If adding from a different restaurant, reset cart
		if (this.restaurantId !== null && this.restaurantId !== restId && this.items.length > 0) {
			const confirmReset = confirm(
				`আপনার কার্টে ইতিমধ্যে "${this.restaurantName}"-এর আইটেম আছে। কার্ট খালি করে নতুন রেস্তোরাঁ থেকে অর্ডার করতে চান?`
			);
			if (!confirmReset) return false;
			this.clear();
		}

		this.restaurantId = restId;
		this.restaurantName = restName;

		// Create unique key based on item id and sorted addons
		const addonKey = addons
			.map((a) => a.id)
			.sort()
			.join('-');
		const cartItemId = `${item.id}_${addonKey}`;

		const existing = this.items.find((i) => i.id === cartItemId);
		if (existing) {
			existing.quantity += quantity;
		} else {
			this.items.push({
				id: cartItemId,
				menuItemId: item.id,
				name: item.name,
				price: item.price,
				quantity,
				addons
			});
		}

		this.persist();
		pixel.trackAddToCart({
			id: item.id,
			name: item.name,
			price: item.price,
			quantity,
			restaurantName: restName
		});
		return true;
	}

	updateQuantity(cartItemId: string, delta: number) {
		const idx = this.items.findIndex((i) => i.id === cartItemId);
		if (idx > -1) {
			this.items[idx].quantity += delta;
			if (this.items[idx].quantity <= 0) {
				this.items.splice(idx, 1);
			}
		}
		if (this.items.length === 0) {
			this.restaurantId = null;
			this.restaurantName = '';
			this.discountAmount = 0;
			this.couponCode = '';
		}
		this.persist();
	}

	removeItem(cartItemId: string) {
		this.items = this.items.filter((i) => i.id !== cartItemId);
		if (this.items.length === 0) {
			this.restaurantId = null;
			this.restaurantName = '';
			this.discountAmount = 0;
			this.couponCode = '';
		}
		this.persist();
	}

	applyCoupon(code: string, discount: number) {
		this.couponCode = code;
		this.discountAmount = discount;
		this.persist();
	}

	removeCoupon() {
		this.couponCode = '';
		this.discountAmount = 0;
		this.persist();
	}

	clear() {
		this.restaurantId = null;
		this.restaurantName = '';
		this.items = [];
		this.discountAmount = 0;
		this.couponCode = '';
		this.persist();
	}
}

export const cart = new CartStore();
