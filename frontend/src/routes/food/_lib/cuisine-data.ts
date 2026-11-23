// Popular Regional & City Hubs
export const locationHubs = [
  { name: "ডোমার (নীলফামারী)", lat: 26.1044, lng: 88.8354 },
  { name: "নীলফামারী সদর", lat: 25.9318, lng: 88.8475 },
  { name: "দেবীগঞ্জ", lat: 26.1214, lng: 88.7591 },
  { name: "সৈয়দপুর", lat: 25.7787, lng: 88.8974 },
  { name: "রংপুর", lat: 25.7439, lng: 89.2752 },
  { name: "ধানমন্ডি", lat: 23.7461, lng: 90.3742 },
  { name: "বনানী ও গুলশান", lat: 23.7942, lng: 90.4045 },
  { name: "মিরপুর", lat: 23.8041, lng: 90.3654 },
  { name: "উত্তরা", lat: 23.8759, lng: 90.3795 },
];

// Shared shape for the sticky category slider. Food-mode items are built at
// runtime from the real `/restaurants/cuisines` API response (see
// +page.svelte) instead of being hardcoded here.
export interface FoodCuisineItem {
  id: string;
  title: string;
  subtitle: string;
  imageUrl: string;
}

// Turbo Mart Categories
export const martCategories: FoodCuisineItem[] = [
  {
    id: "dairy",
    title: "ডেইরি ও ডিম",
    subtitle: "দুধ, মাখন ও ডিম",
    imageUrl:
      "https://images.unsplash.com/photo-1550583724-b2692b85b150?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "vegetables",
    title: "তাজা শাকসবজি",
    subtitle: "ক্ষেতের টাটকা সবজি",
    imageUrl:
      "https://images.unsplash.com/photo-1546470427-e26264be0b0d?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "essentials",
    title: "চাল, ডাল ও তেল",
    subtitle: "নিত্য প্রয়োজনীয় চাল ও ডাল",
    imageUrl:
      "https://images.unsplash.com/photo-1586201375761-83865001e31c?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "snacks",
    title: "স্ন্যাক্স ও চিপস",
    subtitle: "চিপস ও কুকিজ",
    imageUrl:
      "https://images.unsplash.com/photo-1558961363-fa8fdf82db35?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "drinks",
    title: "জুস ও পানীয়",
    subtitle: "ঠান্ডা বেভারেজ",
    imageUrl:
      "https://images.unsplash.com/photo-1546173159-315724a31696?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "pharmacy",
    title: "ফার্মেসি ও সুরক্ষা",
    subtitle: "ওষুধ ও ফার্স্ট এইড",
    imageUrl:
      "https://images.unsplash.com/photo-1584308666744-24d5c474f2ae?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "personal_care",
    title: "পার্সোনাল কেয়ার",
    subtitle: "সাবান, শ্যাম্পু ও পেস্ট",
    imageUrl:
      "https://images.unsplash.com/photo-1607602132700-068258431c6c?w=500&auto=format&fit=crop&q=80",
  },
  {
    id: "drinks",
    title: "চা ও কফি",
    subtitle: "অ্যারোমা কফি ও চা পাতা",
    imageUrl:
      "https://images.unsplash.com/photo-1514432324607-a09d9b4aefdd?w=500&auto=format&fit=crop&q=80",
  },
];
