import { Cake, Flame, UtensilsCrossed, Zap } from "lucide-svelte";
import Coffee from "lucide-svelte/icons/coffee";
import Drumstick from "lucide-svelte/icons/drumstick";
import Pizza from "lucide-svelte/icons/pizza";
import Sandwich from "lucide-svelte/icons/sandwich";
import Soup from "lucide-svelte/icons/soup";

// Build cuisine list from API (with hardcoded fallback)
export const fallbackCuisines = [
  {
    id: "ALL",
    name_bn: "সকল খাবার",
    name_en: "All Foods",
    filter: "",
    icon: UtensilsCrossed,
  },
  {
    id: "biryani",
    name_bn: "কাচ্চি ও বিরিয়ানি",
    name_en: "Kacchi & Biryani",
    filter: "কাচ্চি",
    icon: Flame,
  },
  {
    id: "burger",
    name_bn: "জুসি বার্গার",
    name_en: "Juicy Burgers",
    filter: "বার্গার",
    icon: Sandwich,
  },
  {
    id: "pizza",
    name_bn: "পিজ্জা ও পাস্তা",
    name_en: "Pizza & Pasta",
    filter: "পিজ্জা",
    icon: Pizza,
  },
  {
    id: "chicken",
    name_bn: "ফ্রাইড চিকেন ও রোস্ট",
    name_en: "Fried Chicken",
    filter: "মোরগ",
    icon: Drumstick,
  },
  {
    id: "rezala",
    name_bn: "শাহী রেজালা ও কারি",
    name_en: "Curry & Rezala",
    filter: "রেজালা",
    icon: UtensilsCrossed,
  },
  {
    id: "chinese",
    name_bn: "চাইনিজ ও স্যুপ",
    name_en: "Chinese & Soup",
    filter: "স্যুপ",
    icon: Soup,
  },
  {
    id: "dessert",
    name_bn: "মিষ্টি ও ডেজার্ট",
    name_en: "Sweets & Desserts",
    filter: "মিষ্টি",
    icon: Cake,
  },
  {
    id: "beverage",
    name_bn: "চা, কফি ও ড্রিংকস",
    name_en: "Coffee & Drinks",
    filter: "কফি",
    icon: Coffee,
  },
  {
    id: "rice",
    name_bn: "রাইস ডিশ ও পোলাও",
    name_en: "Rice & Polao",
    filter: "রাইস",
    icon: UtensilsCrossed,
  },
  {
    id: "shawarma",
    name_bn: "শর্মা ও রোলস",
    name_en: "Shawarma & Rolls",
    filter: "বার্গার",
    icon: Sandwich,
  },
  {
    id: "khichuri",
    name_bn: "খিচুড়ি ও ভুনা মাংস",
    name_en: "Khichuri & Meat",
    filter: "কাচ্চি",
    icon: Flame,
  },
  {
    id: "sweets",
    name_bn: "মিষ্টি ও দই",
    name_en: "Sweets & Curd",
    filter: "মিষ্টি",
    icon: Cake,
  },
  {
    id: "mart",
    name_bn: "১০-মি. এক্সপ্রেস মার্ট",
    name_en: "10-Min Turbo Mart",
    filter: "দুধ",
    icon: Zap,
  },
];
