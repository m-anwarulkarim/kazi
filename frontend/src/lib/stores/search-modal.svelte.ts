export interface SearchRestaurantItem {
	id: string;
	business_name: string;
	name?: string;
	slug?: string;
	rating_avg?: number;
	rating?: number;
	distance_km?: number;
	prep_time_avg?: number;
	banner_url?: string;
	logo_url?: string;
}

export interface SearchDishItem {
	id: string;
	restaurantId: string;
	restaurantName: string;
	name: string;
	description?: string;
	basePrice: number;
	discountPrice: number;
	imageUrl?: string;
}

class SearchModalStore {
	isOpen = $state(false);
	searchQuery = $state('');
	restaurants = $state<SearchRestaurantItem[]>([]);
	dishes = $state<SearchDishItem[]>([]);
	onSelectKeywordCallback = $state<((kw: string) => void) | null>(null);

	open(query?: string) {
		if (query !== undefined && query !== null) {
			this.searchQuery = query;
		}
		this.isOpen = true;
	}

	close() {
		this.isOpen = false;
	}

	toggle() {
		this.isOpen = !this.isOpen;
	}

	setData(restaurants: SearchRestaurantItem[], dishes: SearchDishItem[]) {
		this.restaurants = restaurants;
		this.dishes = dishes;
	}

	selectKeyword(kw: string) {
		this.searchQuery = kw;
		if (this.onSelectKeywordCallback) {
			this.onSelectKeywordCallback(kw);
		}
	}
}

export const searchModal = new SearchModalStore();
