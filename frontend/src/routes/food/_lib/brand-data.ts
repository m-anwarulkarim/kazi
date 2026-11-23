import Pizza from "lucide-svelte/icons/pizza";
import { Star } from "lucide-svelte";

// Foodpanda/Rappi Style "Top Brands" Data
export interface TopBrandItem {
  id: string;
  name: string;
  logoType:
    | "mcdonalds"
    | "kfc"
    | "kacchi"
    | "sultans"
    | "chillox"
    | "pizzahut"
    | "burgerking"
    | "dominos"
    | "takeout"
    | "secretrecipe"
    | "cp"
    | "bfc";
  query: string;
}

/** @deprecated Top brands are real nearby merchants now (see food/+page.svelte). */
export const topBrands: TopBrandItem[] = [];
