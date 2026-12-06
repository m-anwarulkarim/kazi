import type { AiSupportKeys } from '../en/ai_support.js';

/**
 * KAZI AI Assistant, Support, Notifications, Reviews & Legal — Bengali (বাংলা)
 * Strictly type-checked 1:1 against English keys (`Record<AiSupportKeys, string>`).
 */
const aiSupport: Partial<Record<AiSupportKeys, string>> = {

	// ---------------------------------------------------------------------------
	// KAZI AI Assistant & Chat
	// ---------------------------------------------------------------------------
	p4_30d_spent: "৩০ দিনে খরচ",
	p4_add_to_cart: "কার্টে যোগ করুন",
	p4_add_whole_bundle_to_cart: "পুরো বান্ডেল কার্টে যোগ করুন",
	p4_ai_coach_recommendation: "AI পরামর্শ ও খরচ বিশ্লেষণ",
	p4_ai_custom_bundle_generated: "AI কাস্টম বান্ডেল তৈরি হয়েছে!",
	p4_ai_generative_custom_bundle_builder: "AI জেনারেটিভ কাস্টম বান্ডেল ও গিফট বাস্কেট",
	p4_ai_photo_to_order_gemini_vision: "AI ফটো-টু-অর্ডার (Gemini Vision)",
	p4_ai_photo_to_order_kazi: "AI ফটো-টু-অর্ডার | KAZI",
	p4_ai_spending_coach_last_30_days: "AI স্পেন্ডিং কোচ (গত ৩০ দিন)",
	p4_all_items_from_p0_added_to: "\"{p0}\" এর সব আইটেম কার্টে যোগ হয়েছে!",
	p4_allergen: "অ্যালার্জেন সতর্কতা:",
	p4_allergen_blocked_hint: "এই খাবারগুলোতে যারা খাবেন তাদের অ্যালার্জেন আছে। নিরাপদ বিকল্প চাইলে বলুন।",
	p4_allergen_blocked_title: "অ্যালার্জেন নিরাপত্তা ব্লক",
	p4_allergen_guard_blocked_p0_contains_p1: "অ্যালার্জেন গার্ড ব্লক: {p0}-এ {p1} রয়েছে",
	p4_analyzing_dish_with_vision_ai: "AI ছবি বিশ্লেষণ করছে...",
	p4_blocked_by_guard: "অ্যালার্জেন গার্ডে ব্লকড",
	p4_building: "তৈরি হচ্ছে...",
	p4_change_photo: "ছবি পরিবর্তন",
	p4_del_fees: "ডেলিভারি ফি",
	p4_detect_dish_find_matches: "AI দিয়ে খুঁজুন ও অর্ডার করুন",
	p4_failed_to_analyze_image: "সার্ভারে সংযোগ বিচ্ছিন্ন হয়েছে",
	p4_failed_to_generate_bundle: "বান্ডেল তৈরি করা যায়নি",
	p4_failed_to_process_image: "ছবি লোড করা যায়নি",
	p4_generate_bundle: "বান্ডেল তৈরি করুন",
	p4_loading_ai_spending_coach: "AI ফিন্যান্সিয়াল কোচ বিশ্লেষণ লোড হচ্ছে...",
	p4_max_budget_bdt: "সর্বোচ্চ বাজেট (৳)",
	p4_minimum_budget_is_100: "ন্যূনতম বাজেট ৳১০০",
	p4_monthly_budget_target_updated: "বাজেট লক্ষ্যমাত্রা আপডেট হয়েছে!",
	p4_monthly_budget_usage: "মাসিক বাজেট ব্যবহার",
	p4_occasion_theme: "উপলক্ষ বা থিম",
	p4_optional_dish_hint: "যদি নির্দিষ্ট কোনো স্বাদ বা আইটেম চান...",
	p4_optional_hint_e_g_kacchi_burger: "ঐচ্ছিক হিন্ট (যেমন: কাচ্চি, বার্গার, চা)",
	p4_orders: "মোট অর্ডার",
	p4_p0_added_to_cart: "{p0} কার্টে যোগ হয়েছে",
	p4_photo_analyzed_successfully: "ছবি শনাক্তকরণ সম্পন্ন!",
	p4_please_select_an_image_file: "অনুগ্রহ করে একটি ছবির ফাইল নির্বাচন করুন",
	p4_please_sign_in_to_use_ai: "ছবি থেকে অর্ডার করতে অনুগ্রহ করে লগইন করুন",
	p4_please_upload_or_capture_a_photo: "আগে একটি খাবারের ছবি আপলোড করুন",
	p4_safe_for_your_profile: "আপনার প্রোফাইল অনুযায়ী নিরাপদ",
	p4_save: "আপডেট",
	p4_saved: "কুপন সাশ্রয়",
	p4_set_monthly_budget_goal: "মাসিক বাজেট সেট করুন",
	p4_set_your_monthly_delivery_target_so: "আপনার মাসিক অর্ডার বাজেট নির্ধারণ করলে AI স্পেন্ডিং কোচ অতিরিক্ত খরচের আগে সতর্ক করবে।",
	p4_show_safe_alternatives: "নিরাপদ বিকল্প দেখাও",
	p4_snap_or_upload_any_dish_or: "খাবার, বিরিয়ানি, ড্রিংক বা গ্রোসারির ছবি তুলুন — AI তাৎক্ষণিক কাছাকাছি দোকানের মেনু খুঁজে দেবে।",
	p4_spend_by_vertical: "খরচের ক্যাটাগরি বিভাজন",
	p4_upload_a_food_or_grocery_photo: "বাম দিক থেকে যেকোনো খাবারের ছবি দিলে আমরা আমাদের রেস্তোরাঁ ও গ্রোসারি ক্যাটালগ থেকে সেরা মিলগুলো অ্যালার্জেন চেকসহ দেখাব।",
	p4_upload_dish_photo_or_open_camera: "খাবারের ছবি আপলোড বা ক্যামেরা খুলুন",
	p4_view_subscription_boxes: "সাবস্ক্রিপশন বক্স দেখুন →",
	p4_visual_menu_grocery_recognition: "ছবি দেখে সরাসরি মেনু ম্যাচিং",

	// ---------------------------------------------------------------------------
	// Customer Support & Refund Help
	// ---------------------------------------------------------------------------
	admin_note_174: "অ্যাডমিন নোট:",
	back_to_support_center: "সাপোর্ট সেন্টারে ফিরুন",
	claimed_175: "দাবিকৃত",
	credited_to_wallet: "ওয়ালেটে জমা",
	describe_the_reason_for_your_refund_request: "রিফান্ডের কারণ বিস্তারিত লিখুন...",
	enter_order_id: "অর্ডার আইডি",
	failed_to_submit_refund_claim: "রিফান্ড দাবি জমা করতে ব্যর্থ হয়েছে",
	my_refund_claims: "আমার রিফান্ড দাবিসমূহ",
	no_refund_claims: "কোনো রিফান্ড দাবি নেই",
	order_id_172: "অর্ডার আইডি *",
	order_id_amount_and_reason_are_required: "অর্ডার আইডি, পরিমাণ ও কারণ আবশ্যক",
	original_payment_method: "মূল পেমেন্ট মাধ্যমে",
	p4_toast_12c1b678: "বিষয় কমপক্ষে ৫ অক্ষর হতে হবে",
	p4_toast_2926a9a1: "বিষয় ও বিবরণ আবশ্যক",
	p4_toast_7ed7e461: "সাপোর্ট টিকেট সফলভাবে তৈরি হয়েছে!",
	p4_toast_a35cb81a: "বিবরণ কমপক্ষে ১০ অক্ষর হতে হবে",
	p4_toast_a9cf4292: "সাপোর্ট টিকেট ফর্মে নিয়ে আসা হয়েছে। অনুগ্রহ করে বিবরণ দিন।",
	p4_toast_ef0a2538: "টিকেট লোড করতে সমস্যা হয়েছে",
	refund_claim_submitted_successfully: "রিফান্ড দাবি সফলভাবে জমা হয়েছে!",
	refund_destination: "রিফান্ড গন্তব্য",
	submit_and_track_refund_requests_for_your_orders: "টিকেটের বিপরীতে রিফান্ডের জন্য আবেদন করুন",
	submit_new_refund_claim: "নতুন রিফান্ড দাবি জমা দিন",
	submit_refund_claim: "রিফান্ড দাবি জমা দিন",
	you_have_not_submitted_any_refund_claims_yet: "আপনার কোনো রিফান্ড দাবি এখনও জমা দেওয়া হয়নি।",

	// ---------------------------------------------------------------------------
	// Notifications & Alerts
	// ---------------------------------------------------------------------------
	click_the_site_infolock_icon_in_your_address_bar_a: "ডিভাইসের স্ক্রিনে নোটিফিকেশন পেতে অ্যাড্রেস বারের বামের আইকন (লক বা সেটিংস) থেকে Notifications Allow করুন।",
	device_push_notifications_are_now_active: "ডিভাইস নোটিফিকেশন সফলভাবে চালু হয়েছে!",
	enable: "অনুমতি দিন",
	enable_browser_push_notifications: "ব্রাউজার পুশ নোটিফিকেশন চালু করুন",
	explore: "খাবার দেখুন →",
	failed_to_send_test_push: "নোটিফিকেশন পাঠাতে সমস্যা হয়েছে",
	get_instant_realtime_alerts_for_orders_and_exclusi: "অর্ডার আপডেট ও অফার সাথে সাথে স্ক্রিনে পেতে নোটিফিকেশন এলাউ করুন",
	notifications_are_blocked_in_browser_click_the_loc: "ব্রাউজারে নোটিফিকেশন ব্লক করা আছে! অ্যাড্রেস বারের বামের সাইট আইকন (লক বা সেটিংস) থেকে Notifications: Allow করুন।",
	notifications_blocked_click_the_locksettings_icon: "ব্রাউজারে নোটিফিকেশন ব্লক করা আছে! অ্যাড্রেস বারের বামের সাইট আইকন (লক বা সেটিংস) থেকে Notifications Allow করুন।",
	notifications_blocked_in_browser: "ব্রাউজারে নোটিফিকেশন ব্লক করা আছে",
	notifications_kazi_superapp: "নোটিফিকেশন | KAZI SuperApp",
	order_updates_exclusive_offers_and_alerts_will_app: "অর্ডার আপডেট, অফার ও প্রোমো সব এখানে আসবে",
	please_click_allow_on_the_browser_notification_pro: "ব্রাউজার নোটিফিকেশন পারমিশন বক্সে \"Allow\" দিন।",
	push_notifications_enabled: "পুশ নোটিফিকেশন সফলভাবে চালু হয়েছে!",
	recheck: "যাচাই করুন",
	sign_in_to_view_notifications: "নোটিফিকেশন দেখতে লগইন করুন",
	test_push: "টেস্ট পুশ",
	test_push_sent_check_your_device_notification: "টেস্ট পুশ পাঠানো হয়েছে (ডিভাইসের নোটিফিকেশন চেক করুন)!",

	// ---------------------------------------------------------------------------
	// Reviews & Ratings
	// ---------------------------------------------------------------------------
	add_photos_up_to_3: "ফটো যোগ করুন (সর্বোচ্চ ৩টি)",
	all_delivered_orders_reviewed: "সব অর্ডারে রিভিউ দেওয়া হয়ে গেছে!",
	leave_a_review_after_receiving_an_order: "ডেলিভারি পাওয়ার পর রিভিউ দিন",
	loading_reviews: "রিভিউ লোড হচ্ছে...",
	manage_your_ratings_and_feedback: "আপনার রিভিউ ও রেটিং",
	my_reviews: "আমার রিভিউ",
	new_deliveries_will_appear_here_once_completed: "নতুন ডেলিভারি পেলে এখানে দেখতে পাবেন",
	no_reviews_submitted_yet: "এখনো কোনো রিভিউ দেননি",
	please_select_a_star_rating: "রেটিং দিন",
	rate_order: "রিভিউ দিন",
	review_submitted_successfully: "রিভিউ সফলভাবে জমা হয়েছে!",
	share_your_experience_optional: "আপনার অভিজ্ঞতা শেয়ার করুন (ঐচ্ছিক)...",
	sign_in_to_view_your_reviews: "রিভিউ দেখতে লগইন করুন",
	write_review: "রিভিউ লিখুন",
	you_can_attach_up_to_3_photos: "সর্বোচ্চ ৩টি ফটো যোগ করা যায়",
};

export default aiSupport;
