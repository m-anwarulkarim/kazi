import type { AiSupportKeys } from '../en/ai_support.js';

/**
 * KAZI AI Assistant, Support, Notifications, Reviews & Legal — Arabic (RTL)
 * Organized by UI route/feature section with comments for maintainability.
 */
const aiSupport: Partial<Record<AiSupportKeys, string>> = {

	// ---------------------------------------------------------------------------
	// KAZI AI Assistant & Chat
	// ---------------------------------------------------------------------------
	p4_30d_spent: "الإنفاق خلال 30 يوماً",
	p4_add_to_cart: "أضف إلى السلة",
	p4_add_whole_bundle_to_cart: "أضف الباقة كاملة إلى السلة",
	p4_ai_coach_recommendation: "توصية مدرب الذكاء الاصطناعي",
	p4_ai_custom_bundle_generated: "تم إنشاء الباقة المخصصة بالذكاء الاصطناعي!",
	p4_ai_generative_custom_bundle_builder: "منشئ الباقات المخصصة بالذكاء الاصطناعي",
	p4_ai_photo_to_order_gemini_vision: "الطلب عبر الصور بالذكاء الاصطناعي (Gemini Vision)",
	p4_ai_photo_to_order_kazi: "الطلب عبر الصور بالذكاء الاصطناعي | KAZI",
	p4_ai_spending_coach_last_30_days: "مدرب الإنفاق الذكي (آخر 30 يوماً)",
	p4_all_items_from_p0_added_to: "تمت إضافة جميع العناصر من \"{p0}\" إلى السلة!",
	p4_allergen: "مسبّب حساسية:",
	p4_allergen_blocked_hint: "تحتوي هذه الأطباق على مسبّبات حساسية لمن يتناولون الطعام. اطلب مني بدائل آمنة.",
	p4_allergen_blocked_title: "حظر لسلامة الحساسية",
	p4_allergen_guard_blocked_p0_contains_p1: "حظر حارس الحساسية: {p0} يحتوي على {p1}",
	p4_analyzing_dish_with_vision_ai: "جارٍ تحليل الطبق بواسطة الذكاء الاصطناعي البصري...",
	p4_blocked_by_guard: "محظور بواسطة الحماية",
	p4_building: "جارٍ الإنشاء...",
	p4_change_photo: "تغيير الصورة",
	p4_del_fees: "رسوم التوصيل",
	p4_detect_dish_find_matches: "تعرّف على الطبق وابحث عن مطابقات",
	p4_failed_to_analyze_image: "تعذر تحليل الصورة",
	p4_failed_to_generate_bundle: "تعذر إنشاء الباقة",
	p4_failed_to_process_image: "تعذر معالجة الصورة",
	p4_generate_bundle: "إنشاء الباقة",
	p4_loading_ai_spending_coach: "جارٍ تحميل مدرب الإنفاق الذكي...",
	p4_max_budget_bdt: "الحد الأقصى للميزانية (BDT)",
	p4_minimum_budget_is_100: "الحد الأدنى للميزانية هو ৳100",
	p4_monthly_budget_target_updated: "تم تحديث هدف الميزانية الشهرية!",
	p4_monthly_budget_usage: "استهلاك الميزانية الشهرية",
	p4_occasion_theme: "المناسبة / الطابع",
	p4_optional_dish_hint: "تلميح اختياري للطبق...",
	p4_optional_hint_e_g_kacchi_burger: "تلميح اختياري (مثل: كاتشي، برغر، حليب)",
	p4_orders: "الطلبات",
	p4_p0_added_to_cart: "تمت إضافة {p0} إلى السلة",
	p4_photo_analyzed_successfully: "تم تحليل الصورة بنجاح!",
	p4_please_select_an_image_file: "يرجى اختيار ملف صورة",
	p4_please_sign_in_to_use_ai: "يرجى تسجيل الدخول لاستخدام الطلب عبر الصور بالذكاء الاصطناعي",
	p4_please_upload_or_capture_a_photo: "يرجى رفع صورة أو التقاطها أولاً",
	p4_safe_for_your_profile: "آمن لملفك الشخصي",
	p4_save: "حفظ",
	p4_saved: "تم الحفظ",
	p4_set_monthly_budget_goal: "تحديد هدف الميزانية الشهرية",
	p4_set_your_monthly_delivery_target_so: "حدّد هدفك الشهري لطلبات التوصيل ليقوم مدرب الذكاء الاصطناعي بتنبيهك قبل تجاوز الميزانية.",
	p4_show_safe_alternatives: "عرض البدائل الآمنة",
	p4_snap_or_upload_any_dish_or: "التقط صورة أو ارفع صورة أي طبق أو منتج بقالة — سيعثر Gemini Vision على مطابقات دقيقة في المتاجر مع فحص حارس الحساسية.",
	p4_spend_by_vertical: "الإنفاق حسب القسم",
	p4_upload_a_food_or_grocery_photo: "ارفع صورة طعام أو بقالة على اليسار وسنطابقها مع مخزون المتاجر المباشر مع فحص فوري لحارس الحساسية بالذكاء الاصطناعي.",
	p4_upload_dish_photo_or_open_camera: "ارفع صورة الطبق أو افتح الكاميرا",
	p4_view_subscription_boxes: "عرض صناديق الاشتراك ←",
	p4_visual_menu_grocery_recognition: "التعرّف البصري على القوائم والبقالة",

	// ---------------------------------------------------------------------------
	// Customer Support & Refund Help
	// ---------------------------------------------------------------------------
	admin_note_174: "ملاحظة الإدارة:",
	back_to_support_center: "العودة إلى مركز الدعم",
	claimed_175: "تمت المطالبة",
	credited_to_wallet: "أُضيف إلى المحفظة",
	describe_the_reason_for_your_refund_request: "اشرح سبب طلب استرداد المبلغ...",
	enter_order_id: "أدخل رقم الطلب",
	failed_to_submit_refund_claim: "تعذر إرسال طلب استرداد المبلغ",
	my_refund_claims: "طلبات الاسترداد الخاصة بي",
	no_refund_claims: "لا توجد طلبات استرداد",
	order_id_172: "رقم الطلب *",
	order_id_amount_and_reason_are_required: "رقم الطلب والمبلغ والسبب مطلوبة",
	original_payment_method: "وسيلة الدفع الأصلية",
	p4_toast_12c1b678: "يجب أن يكون الموضوع 5 أحرف على الأقل",
	p4_toast_2926a9a1: "الموضوع والتفاصيل مطلوبان",
	p4_toast_7ed7e461: "تم إنشاء تذكرة الدعم بنجاح!",
	p4_toast_a35cb81a: "يجب أن تكون التفاصيل 10 أحرف على الأقل",
	p4_toast_a9cf4292: "تم نقلك إلى نموذج تذكرة الدعم. يرجى كتابة التفاصيل.",
	p4_toast_ef0a2538: "حدث خطأ أثناء تحميل التذاكر",
	refund_claim_submitted_successfully: "تم إرسال طلب الاسترداد بنجاح!",
	refund_destination: "وجهة الاسترداد",
	submit_and_track_refund_requests_for_your_orders: "قدّم طلبات الاسترداد لطلباتك وتابع حالتها",
	submit_new_refund_claim: "تقديم طلب استرداد جديد",
	submit_refund_claim: "إرسال طلب الاسترداد",
	you_have_not_submitted_any_refund_claims_yet: "لم تقم بتقديم أي طلبات استرداد بعد.",

	// ---------------------------------------------------------------------------
	// Notifications & Alerts
	// ---------------------------------------------------------------------------
	click_the_site_infolock_icon_in_your_address_bar_a: "انقر على أيقونة معلومات الموقع/القفل في شريط العناوين واضبط الإشعارات على «سماح».",
	device_push_notifications_are_now_active: "إشعارات الجهاز الفورية مفعّلة الآن!",
	enable: "تفعيل",
	enable_browser_push_notifications: "تفعيل إشعارات المتصفح الفورية",
	explore: "استكشف ←",
	failed_to_send_test_push: "تعذر إرسال الإشعار التجريبي",
	get_instant_realtime_alerts_for_orders_and_exclusi: "احصل على تنبيهات فورية ومباشرة للطلبات والعروض الحصرية",
	notifications_are_blocked_in_browser_click_the_loc: "⚠️ الإشعارات محظورة في المتصفح! انقر على أيقونة القفل/الإعدادات بجانب شريط العناوين واختر السماح بالإشعارات.",
	notifications_blocked_click_the_locksettings_icon: "⚠️ الإشعارات محظورة! انقر على أيقونة القفل/الإعدادات في شريط العناوين للسماح بها.",
	notifications_blocked_in_browser: "الإشعارات محظورة في المتصفح",
	notifications_kazi_superapp: "الإشعارات | KAZI SuperApp",
	order_updates_exclusive_offers_and_alerts_will_app: "ستظهر هنا تحديثات الطلبات والعروض الحصرية والتنبيهات",
	please_click_allow_on_the_browser_notification_pro: "⚠️ يرجى النقر على \"سماح\" في نافذة إشعارات المتصفح.",
	push_notifications_enabled: "🎉 تم تفعيل الإشعارات الفورية!",
	recheck: "إعادة التحقق",
	sign_in_to_view_notifications: "سجّل الدخول لعرض الإشعارات",
	test_push: "إشعار تجريبي",
	test_push_sent_check_your_device_notification: "🎉 تم إرسال الإشعار التجريبي (تحقق من إشعارات جهازك)!",

	// ---------------------------------------------------------------------------
	// Reviews & Ratings
	// ---------------------------------------------------------------------------
	add_photos_up_to_3: "إضافة صور (بحد أقصى 3)",
	all_delivered_orders_reviewed: "تم تقييم جميع الطلبات المُسلّمة!",
	leave_a_review_after_receiving_an_order: "اترك تقييماً بعد استلام أي طلب",
	loading_reviews: "جارٍ تحميل التقييمات...",
	manage_your_ratings_and_feedback: "إدارة تقييماتك وملاحظاتك",
	my_reviews: "تقييماتي",
	new_deliveries_will_appear_here_once_completed: "ستظهر الطلبات المُسلّمة الجديدة هنا فور اكتمالها",
	no_reviews_submitted_yet: "لم يتم إرسال أي تقييمات بعد",
	please_select_a_star_rating: "يرجى اختيار تقييم بالنجوم",
	rate_order: "تقييم الطلب",
	review_submitted_successfully: "تم إرسال التقييم بنجاح!",
	share_your_experience_optional: "شارك تجربتك (اختياري)...",
	sign_in_to_view_your_reviews: "سجّل الدخول لعرض تقييماتك",
	write_review: "اكتب تقييماً",
	you_can_attach_up_to_3_photos: "يمكنك إرفاق ما يصل إلى 3 صور",
};

export default aiSupport;
