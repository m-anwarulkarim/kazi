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
	autoStartVoice = $state(false);
	autoTriggerImage = $state(false);
	pendingImageFile = $state<File | null>(null);
	private imageTriggerFn: (() => void) | null = null;
	private voiceTriggerFn: (() => void) | null = null;

	registerImageTrigger(fn: (() => void) | null) {
		this.imageTriggerFn = fn;
	}

	registerVoiceTrigger(fn: (() => void) | null) {
		this.voiceTriggerFn = fn;
	}

	open(query?: string) {
		if (query !== undefined && query !== null) {
			this.searchQuery = query;
		}
		this.isOpen = true;
	}

	openWithVoice() {
		this.isOpen = true;
		if (this.voiceTriggerFn) {
			this.autoStartVoice = false;
			this.voiceTriggerFn();
		} else {
			this.autoStartVoice = true;
		}
	}

	openWithImage() {
		this.isOpen = true;
		if (this.imageTriggerFn) {
			// Fire synchronously inside the user click gesture so browsers don't block the file picker
			this.autoTriggerImage = false;
			this.imageTriggerFn();
		} else {
			this.autoTriggerImage = true;
		}
	}

	openWithImageFile(file: File) {
		this.pendingImageFile = file;
		this.autoTriggerImage = false;
		this.autoStartVoice = false;
		this.isOpen = true;
	}

	close() {
		this.isOpen = false;
		this.autoStartVoice = false;
		this.autoTriggerImage = false;
		this.pendingImageFile = null;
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
