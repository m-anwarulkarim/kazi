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

export const topBrands: TopBrandItem[] = [
  {
    id: "mcdonalds",
    name: "McDonald's",
    logoType: "mcdonalds",
    query: "বার্গার",
  },
  { id: "kfc", name: "KFC", logoType: "kfc", query: "কেএফসি" },
  {
    id: "kacchi-bhai",
    name: "কাচ্চি ভাই",
    logoType: "kacchi",
    query: "কাচ্চি ভাই",
  },
  {
    id: "sultans-dine",
    name: "Sultan's Dine",
    logoType: "sultans",
    query: "সুলতান",
  },
  { id: "chillox", name: "Chillox", logoType: "chillox", query: "চিলক্স" },
  {
    id: "pizza-hut",
    name: "Pizza Hut",
    logoType: "pizzahut",
    query: "পিজ্জা হাট",
  },
  {
    id: "burger-king",
    name: "Burger King",
    logoType: "burgerking",
    query: "বার্গার কিং",
  },
  { id: "dominos", name: "Domino's", logoType: "dominos", query: "ডমিনোজ" },
  { id: "takeout", name: "Takeout", logoType: "takeout", query: "টেকআউট" },
  {
    id: "secret-recipe",
    name: "Secret Recipe",
    logoType: "secretrecipe",
    query: "সিক্রেট রেসিপি",
  },
  { id: "cp-five-star", name: "CP Five Star", logoType: "cp", query: "সিপি" },
  { id: "bfc", name: "BFC", logoType: "bfc", query: "বিএফসি" },
];
