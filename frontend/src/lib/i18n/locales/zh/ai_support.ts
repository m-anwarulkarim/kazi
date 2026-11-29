/**
 * KAZI AI Assistant, Support, Notifications, Reviews & Legal — Simplified Chinese (简体中文)
 * Organized by UI route/feature section with comments for maintainability.
 */
import type { AiSupportKeys } from '../en/ai_support.js';

const aiSupport: Partial<Record<AiSupportKeys, string>> = {

	// ---------------------------------------------------------------------------
	// KAZI AI Assistant & Chat
	// ---------------------------------------------------------------------------
	p4_30d_spent: "近 30 天支出",
	p4_add_to_cart: "加入购物车",
	p4_add_whole_bundle_to_cart: "将整个套餐加入购物车",
	p4_ai_coach_recommendation: "AI 教练建议",
	p4_ai_custom_bundle_generated: "AI 自定义套餐已生成！",
	p4_ai_generative_custom_bundle_builder: "AI 生成式自定义套餐构建器",
	p4_ai_photo_to_order_gemini_vision: "AI 拍照点单 (Gemini Vision)",
	p4_ai_photo_to_order_kazi: "AI 拍照点单 | KAZI",
	p4_ai_spending_coach_last_30_days: "AI 消费教练（近 30 天）",
	p4_all_items_from_p0_added_to: "“{p0}”中的所有商品已加入购物车！",
	p4_allergen: "过敏原：",
	p4_allergen_blocked_hint: "这些菜品含有用餐人员的过敏原。向我咨询安全替代品。",
	p4_allergen_blocked_title: "过敏原安全拦截",
	p4_allergen_guard_blocked_p0_contains_p1: "过敏原防护已拦截：{p0} 含有 {p1}",
	p4_analyzing_dish_with_vision_ai: "正在使用视觉 AI 分析菜品...",
	p4_blocked_by_guard: "已被防护拦截",
	p4_building: "正在生成...",
	p4_change_photo: "更换照片",
	p4_del_fees: "配送费",
	p4_detect_dish_find_matches: "识别菜品并查找匹配商品",
	p4_failed_to_analyze_image: "图片分析失败",
	p4_failed_to_generate_bundle: "生成套餐失败",
	p4_failed_to_process_image: "处理图片失败",
	p4_generate_bundle: "生成套餐",
	p4_loading_ai_spending_coach: "正在加载 AI 消费教练...",
	p4_max_budget_bdt: "最高预算 (BDT)",
	p4_minimum_budget_is_100: "最低预算为 ৳100",
	p4_monthly_budget_target_updated: "每月预算目标已更新！",
	p4_monthly_budget_usage: "每月预算使用情况",
	p4_occasion_theme: "场合 / 主题",
	p4_optional_dish_hint: "可选菜品提示...",
	p4_optional_hint_e_g_kacchi_burger: "可选提示（例如 Kacchi、汉堡、牛奶）",
	p4_orders: "订单",
	p4_p0_added_to_cart: "已将 {p0} 加入购物车",
	p4_photo_analyzed_successfully: "照片分析成功！",
	p4_please_select_an_image_file: "请选择图片文件",
	p4_please_sign_in_to_use_ai: "请登录后使用 AI 拍照点单",
	p4_please_upload_or_capture_a_photo: "请先上传或拍摄一张照片",
	p4_safe_for_your_profile: "符合您的饮食安全档案",
	p4_save: "保存",
	p4_saved: "已保存",
	p4_set_monthly_budget_goal: "设置每月预算目标",
	p4_set_your_monthly_delivery_target_so: "设置您的每月配送消费目标，以便 AI 教练在超支前及时提醒您。",
	p4_show_safe_alternatives: "查看安全替代品",
	p4_snap_or_upload_any_dish_or: "拍摄或上传任意菜品或生鲜杂货 — Gemini Vision 将结合过敏原防护为您匹配门店现货。",
	p4_spend_by_vertical: "各品类支出",
	p4_upload_a_food_or_grocery_photo: "在左侧上传美食或生鲜杂货照片，我们将实时匹配门店库存并提供即时 AI 过敏原防护检查。",
	p4_upload_dish_photo_or_open_camera: "上传菜品照片或打开相机",
	p4_view_subscription_boxes: "查看订阅礼盒 →",
	p4_visual_menu_grocery_recognition: "视觉菜单与生鲜杂货识别",

	// ---------------------------------------------------------------------------
	// Customer Support & Refund Help
	// ---------------------------------------------------------------------------
	admin_note_174: "管理员备注：",
	back_to_support_center: "返回客服中心",
	claimed_175: "已申请",
	credited_to_wallet: "退回至钱包",
	describe_the_reason_for_your_refund_request: "请描述您申请退款的原因...",
	enter_order_id: "输入订单编号",
	failed_to_submit_refund_claim: "提交退款申请失败",
	my_refund_claims: "我的退款申请",
	no_refund_claims: "暂无退款申请",
	order_id_172: "订单编号 *",
	order_id_amount_and_reason_are_required: "订单编号、金额和原因为必填项",
	original_payment_method: "原支付方式",
	p4_toast_12c1b678: "主题至少需要 5 个字符",
	p4_toast_2926a9a1: "主题和描述为必填项",
	p4_toast_7ed7e461: "客服工单创建成功！",
	p4_toast_a35cb81a: "描述至少需要 10 个字符",
	p4_toast_a9cf4292: "已带入客服工单表单，请填写详细说明。",
	p4_toast_ef0a2538: "加载工单时出错",
	refund_claim_submitted_successfully: "退款申请提交成功！",
	refund_destination: "退款去向",
	submit_and_track_refund_requests_for_your_orders: "提交并追踪您的订单退款申请",
	submit_new_refund_claim: "提交新退款申请",
	submit_refund_claim: "提交退款申请",
	you_have_not_submitted_any_refund_claims_yet: "您尚未提交任何退款申请。",

	// ---------------------------------------------------------------------------
	// Notifications & Alerts
	// ---------------------------------------------------------------------------
	click_the_site_infolock_icon_in_your_address_bar_a: "请点击地址栏中的网站信息/锁形图标，并将“通知”设为“允许”。",
	device_push_notifications_are_now_active: "设备推送通知现已启用！",
	enable: "开启",
	enable_browser_push_notifications: "开启浏览器推送通知",
	explore: "去探索 →",
	failed_to_send_test_push: "发送测试推送失败",
	get_instant_realtime_alerts_for_orders_and_exclusi: "即时接收订单动态和专属优惠的实时提醒",
	notifications_are_blocked_in_browser_click_the_loc: "⚠️ 浏览器已屏蔽通知！请点击地址栏旁的锁形/设置图标并允许通知。",
	notifications_blocked_click_the_locksettings_icon: "⚠️ 通知已被屏蔽！请点击地址栏中的锁形/设置图标以允许通知。",
	notifications_blocked_in_browser: "浏览器中的通知已被屏蔽",
	notifications_kazi_superapp: "通知 | KAZI SuperApp",
	order_updates_exclusive_offers_and_alerts_will_app: "订单更新、专属优惠和提醒将显示在这里",
	please_click_allow_on_the_browser_notification_pro: "⚠️ 请在浏览器通知提示框中点击“允许”。",
	push_notifications_enabled: "🎉 推送通知已开启！",
	recheck: "重新检查",
	sign_in_to_view_notifications: "登录后查看通知",
	test_push: "测试推送",
	test_push_sent_check_your_device_notification: "🎉 测试推送已发送（请查看您的设备通知）！",

	// ---------------------------------------------------------------------------
	// Reviews & Ratings
	// ---------------------------------------------------------------------------
	add_photos_up_to_3: "添加照片（最多 3 张）",
	all_delivered_orders_reviewed: "所有已送达订单均已评价！",
	leave_a_review_after_receiving_an_order: "收到订单后发表评价",
	loading_reviews: "正在加载评价...",
	manage_your_ratings_and_feedback: "管理您的评分与反馈",
	my_reviews: "我的评价",
	new_deliveries_will_appear_here_once_completed: "新订单完成配送后将显示在这里",
	no_reviews_submitted_yet: "暂未提交任何评价",
	please_select_a_star_rating: "请选择星级评分",
	rate_order: "评价订单",
	review_submitted_successfully: "评价提交成功！",
	share_your_experience_optional: "分享您的体验（选填）...",
	sign_in_to_view_your_reviews: "登录后查看您的评价",
	write_review: "撰写评价",
	you_can_attach_up_to_3_photos: "最多可附加 3 张照片",
};

export default aiSupport;
