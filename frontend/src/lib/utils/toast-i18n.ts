import { toast } from 'svelte-sonner';
import { i18n } from '$lib/i18n/index.svelte.js';

// Exact Bengali to English dictionary
const DICT_BN_TO_EN: Record<string, string> = {
	// Server & Network Errors
	'সার্ভার ত্রুটি': 'Server error',
	'সার্ভার এরর': 'Server error',
	'সার্ভারে সমস্যা হয়েছে': 'Server error',
	'সার্ভারে সমস্যা হয়েছে': 'Server error',
	'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে': 'Could not connect to server',
	'সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে': 'Could not connect to server',
	'সার্ভারে যোগাযোগ করা যায়নি': 'Could not connect to server',
	'সার্ভারে যোগাযোগ করা যায়নি': 'Could not connect to server',
	'সার্ভারে যোগাযোগে সমস্যা হয়েছে': 'Server connection error',
	'সার্ভারে যোগাযোগে সমস্যা হয়েছে': 'Server connection error',
	'সার্ভারে যোগাযোগে ত্রুটি': 'Server connection error',
	'সমস্যা হয়েছে': 'Something went wrong',
	'সমস্যা হয়েছে': 'Something went wrong',
	'অপারেশনটি ব্যর্থ হয়েছে': 'Operation failed',
	'অপারেশনটি ব্যর্থ হয়েছে': 'Operation failed',
	'অপারেশনটি সম্পন্ন করা যায়নি': 'Could not complete operation',
	'অপারেশনটি সম্পন্ন করা যায়নি': 'Could not complete operation',
	'অপারেশন সম্পন্ন হয়েছে': 'Operation completed',
	'অপারেশন সম্পন্ন হয়েছে': 'Operation completed',
	'সার্ভার সাড়া দিচ্ছে না': 'Server not responding',
	'সার্ভারে ডাটা সংরক্ষণ করা যায়নি': 'Failed to save data on server',
	'সার্ভার যোগাযোগে ত্রুটি': 'Server connection error',

	// Authentication & Session
	'লগইন সফল হয়েছে!': 'Login successful!',
	'লগইন সফল হয়েছে!': 'Login successful!',
	'লগইন সফল': 'Login successful',
	'লগইন সফল হয়েছে': 'Login successful',
	'লগইন সফল হয়েছে': 'Login successful',
	'লগইন ব্যর্থ হয়েছে': 'Login failed',
	'লগইন ব্যর্থ হয়েছে': 'Login failed',
	'লগইন ব্যর্থ': 'Login failed',
	'অ্যাডমিন লগইন ব্যর্থ হয়েছে': 'Admin login failed',
	'অ্যাডমিন লগইন ব্যর্থ হয়েছে': 'Admin login failed',
	'অ্যাডমিন কনসোলে স্বাগতম!': 'Welcome to Admin Console!',
	'লগআউট সম্পন্ন হয়েছে': 'Signed out successfully',
	'লগআউট সম্পন্ন হয়েছে': 'Signed out successfully',
	'সফলভাবে লগআউট হয়েছে': 'Signed out successfully',
	'সফলভাবে লগআউট হয়েছে': 'Signed out successfully',
	'সেশন শেষ হয়েছে — পুনরায় লগইন করুন': 'Session expired — please sign in again',
	'সেশন শেষ হয়েছে — পুনরায় লগইন করুন': 'Session expired — please sign in again',
	'অননুমোদিত অ্যাক্সেস! এই অ্যাকাউন্টে অ্যাডমিন বা সুপার অ্যাডমিন পারমিশন নেই।':
		'Unauthorized! Admin or Super Admin permission required.',
	'অননুমোদিত অ্যাক্সেস! এই অ্যাকাউন্টে মার্চেন্ট বা রেস্তোরাঁ পার্টনার পারমিশন নেই।':
		'Unauthorized! Merchant partner permission required.',
	'অননুমোদিত অ্যাক্সেস! এই অ্যাকাউন্টে রাইডার বা ডেলিভারি পার্টনার পারমিশন নেই।':
		'Unauthorized! Rider partner permission required.',
	'অননুমোদিত অ্যাক্সেস': 'Unauthorized access',
	'অ্যাকাউন্ট তৈরি হয়েছে! স্বাগতম': 'Account created! Welcome',
	'অ্যাকাউন্ট তৈরি হয়েছে! স্বাগতম': 'Account created! Welcome',
	'অ্যাকাউন্ট ডিলিট করা যায়নি': 'Failed to delete account',
	'অ্যাকাউন্ট ডিলিট করা যায়নি': 'Failed to delete account',
	'আপনার অ্যাকাউন্ট GDPR অনুযায়ী নিরাপদে মুছে ফেলা হয়েছে':
		'Your account has been deleted securely per GDPR',
	'Google Client ID কনফিগারেশন প্রয়োজন। Google Console থেকে Client ID যোগ করুন।':
		'Google Client ID required. Please configure in Google Console.',
	'Google থেকে কোনো ক্রেডেনশিয়াল পাওয়া যায়নি': 'No credentials received from Google',
	'Google দিয়ে সফলভাবে লগইন হয়েছে!': 'Signed in successfully with Google!',
	'Google দিয়ে সফলভাবে লগইন হয়েছে!': 'Signed in successfully with Google!',
	'Google লগইন সম্পন্ন করা যায়নি': 'Could not complete Google login',
	'Google লগইনে ত্রুটি হয়েছে': 'Google sign-in error',
	'Google স্ক্রিপ্ট লোড হতে দেরি হচ্ছে। একটু পর আবার চেষ্টা করুন।':
		'Google script loading slow. Please try again.',

	// CRUD Actions
	'সফলভাবে সংরক্ষিত হয়েছে!': 'Saved successfully!',
	'সফলভাবে সংরক্ষিত হয়েছে!': 'Saved successfully!',
	'সফলভাবে সংরক্ষিত হয়েছে': 'Saved successfully',
	'সফলভাবে সংরক্ষিত হয়েছে': 'Saved successfully',
	'সংরক্ষণ ব্যর্থ হয়েছে': 'Failed to save',
	'সংরক্ষণ ব্যর্থ হয়েছে': 'Failed to save',
	'সংরক্ষণ ব্যর্থ': 'Failed to save',
	'সংরক্ষণ সফল': 'Save successful',
	'সংরক্ষণ সম্পন্ন': 'Saved',
	'সফলভাবে আপডেট হয়েছে!': 'Updated successfully!',
	'সফলভাবে আপডেট হয়েছে!': 'Updated successfully!',
	'সফলভাবে আপডেট হয়েছে': 'Updated successfully',
	'সফলভাবে আপডেট হয়েছে': 'Updated successfully',
	'আপডেট ব্যর্থ হয়েছে': 'Failed to update',
	'আপডেট ব্যর্থ হয়েছে': 'Failed to update',
	'আপডেট ব্যর্থ': 'Failed to update',
	'আপডেট সফল': 'Update successful',
	'সফলভাবে ডিলিট করা হয়েছে': 'Deleted successfully',
	'সফলভাবে ডিলিট করা হয়েছে': 'Deleted successfully',
	'সফলভাবে মুছে ফেলা হয়েছে': 'Deleted successfully',
	'সফলভাবে মুছে ফেলা হয়েছে': 'Deleted successfully',
	'মুছে ফেলা হয়েছে': 'Deleted successfully',
	'মুছে ফেলা হয়েছে': 'Deleted successfully',
	'ডিলিট করা সম্ভব হয়নি': 'Could not delete',
	'ডিলিট করা সম্ভব হয়নি': 'Could not delete',
	'ডিলিট করতে ব্যর্থ': 'Failed to delete',
	'মুছে ফেলতে ব্যর্থ': 'Failed to delete',
	'ডিলিট সফল': 'Delete successful',
	'মুছে ফেলা সম্পন্ন': 'Deleted',
	'ক্লিপবোর্ডে কপি করা হয়েছে!': 'Copied to clipboard!',
	'ক্লিপবোর্ডে কপি করা হয়েছে!': 'Copied to clipboard!',
	'ক্লিপবোর্ডে কপি করা হয়েছে': 'Copied to clipboard',
	'ক্লিপবোর্ডে কপি করা হয়েছে': 'Copied to clipboard',
	'কপি করা হয়েছে': 'Copied',
	'কপি করা হয়েছে': 'Copied',
	'অনুলিপি করা হয়েছে': 'Copied',
	'অনুলিপি করা হয়েছে': 'Copied',
	'তৈরি সম্পন্ন': 'Created successfully',
	'সফলভাবে তৈরি হয়েছে!': 'Created successfully!',
	'সফলভাবে তৈরি হয়েছে!': 'Created successfully!',
	'সফলভাবে তৈরি হয়েছে': 'Created successfully',
	'সফলভাবে তৈরি হয়েছে': 'Created successfully',
	'তৈরি ব্যর্থ': 'Failed to create',
	'তৈরি করতে ব্যর্থ': 'Failed to create',

	// Orders, Cart, Deliveries
	'কার্টে যোগ করা হয়েছে!': 'Added to cart!',
	'কার্টে যোগ করা হয়েছে!': 'Added to cart!',
	'কার্টে যোগ হয়েছে!': 'Added to cart!',
	'কার্টে যোগ হয়েছে!': 'Added to cart!',
	'কার্ট থেকে সরানো হয়েছে': 'Removed from cart',
	'কার্ট থেকে সরানো হয়েছে': 'Removed from cart',
	'কার্ট খালি করা হয়েছে': 'Cart cleared',
	'কার্ট খালি করা হয়েছে': 'Cart cleared',
	'আপনার কার্ট খালি': 'Your cart is empty',
	'অর্ডার করতে অনুগ্রহ করে লগইন করুন': 'Please sign in to place an order',
	'অর্ডার করার সময় ত্রুটি ঘটেছে': 'Error occurred while placing order',
	'অর্ডার করার সময় ত্রুটি ঘটেছে': 'Error occurred while placing order',
	'অর্ডার প্লেস করা সম্ভব হয়নি': 'Could not place order',
	'অর্ডার প্লেস করা সম্ভব হয়নি': 'Could not place order',
	'অর্ডার সফলভাবে প্লেস করা হয়েছে!': 'Order placed successfully!',
	'অর্ডার সফলভাবে প্লেস করা হয়েছে!': 'Order placed successfully!',
	'অর্ডার সফলভাবে সম্পন্ন হয়েছে': 'Order completed successfully',
	'অর্ডার সফলভাবে সম্পন্ন হয়েছে': 'Order completed successfully',
	'অর্ডার বাতিল করা হয়েছে': 'Order cancelled',
	'অর্ডার বাতিল করা হয়েছে': 'Order cancelled',
	'পার্সেল বুকিং সফল হয়েছে!': 'Parcel booked successfully!',
	'পার্সেল বুকিং সফল হয়েছে!': 'Parcel booked successfully!',
	'রাইড বুকিং সফল হয়েছে!': 'Ride booked successfully!',
	'রাইড বুকিং সফল হয়েছে!': 'Ride booked successfully!',
	'রাইডার ডাকা হয়েছে!': 'Rider requested!',
	'রাইডার ডাকা হয়েছে!': 'Rider requested!',
	'রাইডার ডিসপ্যাচ ব্যর্থ হয়েছে': 'Rider dispatch failed',
	'রাইডার ডিসপ্যাচ ব্যর্থ হয়েছে': 'Rider dispatch failed',
	'রাইডার ডাকার সময় সার্ভার ত্রুটি': 'Server error requesting rider',
	'রাইডার ডাকার সময় সার্ভার ত্রুটি': 'Server error requesting rider',
	'পার্সেল বাতিল করা হয়েছে': 'Parcel cancelled',
	'পার্সেল বাতিল করা হয়েছে': 'Parcel cancelled',
	'রাইড বাতিল করা হয়েছে': 'Ride cancelled',
	'রাইড বাতিল করা হয়েছে': 'Ride cancelled',
	'একটি অর্ডার নির্বাচন করুন': 'Please select an order',

	// Forms & Validation
	'সঠিক তথ্য প্রদান করুন': 'Please provide valid information',
	'সবগুলো প্রয়োজনীয় তথ্য পূরণ করুন': 'Please fill in all required fields',
	'ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন': 'Please enter phone/email and password',
	'ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন': 'Please enter phone/email and password',
	'পাসওয়ার্ড মেলেনি': 'Passwords do not match',
	'পাসওয়ার্ড অন্তত ৬ অক্ষরের হতে হবে': 'Password must be at least 6 characters',
	'পাসওয়ার্ড সফলভাবে পরিবর্তন হয়েছে': 'Password changed successfully',
	'ছবির সাইজ ৫MB এর বেশি হতে পারবে না': 'Image size cannot exceed 5MB',
	'ছবির সাইজ ২MB এর বেশি হতে পারবে না': 'Image size cannot exceed 2MB',
	'ফাইল সাইজ বেশি বড়': 'File size is too large',
	'অনুগ্রহ করে একটি ছবি ফাইল নির্বাচন করুন': 'Please select an image file',
	'অনুগ্রহ করে একটি সিটি নির্বাচন করুন': 'Please select a city',
	'অনুগ্রহ করে ক্যাটাগরির ইংরেজি নাম লিখুন': 'Please enter category English name',
	'অনুগ্রহ করে গ্লোবাল ক্যাটাগরির ইংরেজি নাম লিখুন': 'Please enter global category English name',
	'অনুগ্রহ করে ছবির ওয়েব লিংক (URL) দিন': 'Please enter image URL',
	'অনুগ্রহ করে ছবির ওয়েব লিংক (URL) দিন': 'Please enter image URL',
	'অনুগ্রহ করে ট্রানজেকশন রেফারেন্স / TrxID লিখুন': 'Please enter Transaction Reference / TrxID',
	'অনুগ্রহ করে ডেলিভারি ঠিকানা লিখুন': 'Please enter delivery address',
	'অনুগ্রহ করে প্রোডাক্টের নাম লিখুন': 'Please enter product name',
	'অনুগ্রহ করে ব্যর্থতার কারণ উল্লেখ করুন': 'Please specify reason for failure',
	'অনুগ্রহ করে রেস্তোরাঁ বা স্টোর নির্বাচন করুন': 'Please select a restaurant or store',
	'অনুগ্রহ করে সংশ্লিষ্ট স্টোর নির্বাচন করুন': 'Please select associated store',
	'অনুগ্রহ করে সঠিক IPv4 বা IPv6 অ্যাড্রেস প্রদান করুন': 'Please provide a valid IPv4 or IPv6 address',
	'আইপি এড্রেস এবং কারণ উভয়ই আবশ্যক': 'Both IP address and reason are required',
	'আইপি ব্লক করতে সমস্যা হয়েছে': 'Failed to block IP',
	'আইপি ব্লক করতে সমস্যা হয়েছে': 'Failed to block IP',
	'জোনের নাম আবশ্যক': 'Zone name is required',
	'ক্যাটাগরির নাম (English) আবশ্যক': 'Category name (English) is required',
	'ক্যাটাগরির নাম খালি রাখা যাবে না': 'Category name cannot be empty',
	'কুপন কোড লিখুন': 'Please enter coupon code',
	'এই কুপন কোডটি কার্যকর নয়': 'This coupon code is not valid',
	'কমিশন হার ০% থেকে ১০০% এর মধ্যে হতে হবে': 'Commission rate must be between 0% and 100%',

	// OTP
	'OTP পাঠানো হয়েছে': 'OTP sent successfully',
	'OTP পাঠানো হয়েছে': 'OTP sent successfully',
	'OTP পাঠানো যায়নি': 'Failed to send OTP',
	'OTP পাঠানো যায়নি': 'Failed to send OTP',
	'OTP কোড দিন': 'Please enter OTP code',
	'OTP যাচাই সফল হয়েছে': 'OTP verified successfully',
	'OTP যাচাই সফল হয়েছে': 'OTP verified successfully',
	'ভুল OTP কোড': 'Invalid OTP code',
	'আপনার ফোনে ৬ সংখ্যার OTP পাঠানো হয়েছে': 'A 6-digit OTP has been sent to your phone',

	// Approvals & Management
	'অনুমোদন দেওয়া হয়েছে': 'Approval granted',
	'অনুমোদন দেওয়া হয়েছে': 'Approval granted',
	'অ্যাকনলেজ করতে ব্যর্থ': 'Failed to acknowledge',
	'এলার্ট অ্যাকনলেজ করা হয়েছে': 'Alert acknowledged',
	'অ্যাসাইন করতে ব্যর্থ': 'Failed to assign',
	'অ্যাপ্রুভাল রিকোয়েস্ট তৈরি হয়েছে': 'Approval request created',
	'অ্যাপ্রুভাল রিকোয়েস্ট তৈরি হয়েছে': 'Approval request created',
	'স্ট্যাটাস পরিবর্তন সফল হয়েছে': 'Status updated successfully',
	'স্ট্যাটাস পরিবর্তন সফল হয়েছে': 'Status updated successfully',
	'স্ট্যাটাস পরিবর্তন ব্যর্থ': 'Failed to update status',
	'স্ট্যাটাস আপডেট সফল হয়েছে': 'Status updated successfully',
	'স্ট্যাটাস আপডেট সফল হয়েছে': 'Status updated successfully',
	'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে': 'Failed to update status',
	'স্ট্যাটাস আপডেট ব্যর্থ হয়েছে': 'Failed to update status',
	'ক্রম আপডেট ব্যর্থ হয়েছে': 'Failed to update sequence',
	'ক্রম আপডেট ব্যর্থ হয়েছে': 'Failed to update sequence',
	'ক্যাম্পেইন সক্রিয় করা হয়েছে': 'Campaign activated',
	'ক্যাম্পেইন নিষ্ক্রিয় করা হয়েছে': 'Campaign deactivated',
	'ক্যাম্পেইন মুছে ফেলা হয়েছে': 'Campaign deleted',

	// Loading States
	'ডাটা লোড করতে সমস্যা হয়েছে': 'Failed to load data',
	'ডাটা লোড করতে সমস্যা হয়েছে': 'Failed to load data',
	'ডাটা লোড ব্যর্থ': 'Failed to load data',
	'লোড ব্যর্থ': 'Failed to load',
	'লোড ব্যর্থ হয়েছে': 'Failed to load',
	'লোড ব্যর্থ হয়েছে': 'Failed to load',
	'এলার্ট লোড ব্যর্থ': 'Failed to load alerts',
	'অ্যাপ্রুভাল রিকোয়েস্ট লোড ব্যর্থ': 'Failed to load approval requests',
	'অডিট লগ লোড ব্যর্থ': 'Failed to load audit logs',
	'ব্যানার লোড ব্যর্থ': 'Failed to load banners',
	'ক্যাম্পেইন লোড ব্যর্থ': 'Failed to load campaigns',
	'পোস্ট লোড ব্যর্থ': 'Failed to load posts',
	'ক্যাটাগরি লোড ব্যর্থ': 'Failed to load categories',
	'রোল লোড ব্যর্থ': 'Failed to load roles',
	'স্টোর লোড ব্যর্থ': 'Failed to load stores',
	'জোন লোড ব্যর্থ': 'Failed to load zones',
	'ইনভয়েস লোড ব্যর্থ': 'Failed to load invoices',
	'কুরিয়ার লোড ব্যর্থ': 'Failed to load couriers',
	'আইপি ব্লক লোড ব্যর্থ': 'Failed to load IP blocks',
	'ট্রিগার লোড ব্যর্থ': 'Failed to load triggers',
	'অ্যানালিটিক্স লোড করতে সমস্যা হয়েছে': 'Failed to load analytics',
	'অ্যানালিটিক্স লোড করতে সমস্যা হয়েছে': 'Failed to load analytics',

	// Misc & Integrations
	'3PL কুরিয়ার স্ট্যাটাস সিঙ্ক সম্পন্ন হয়েছে!': '3PL courier status synced successfully!',
	'Steadfast, Pathao ও RedX কুরিয়ার কনফিগারেশন সংরক্ষিত হয়েছে!':
		'Steadfast, Pathao & RedX courier configuration saved!',
	'SMTP Host অবশ্যই দিতে হবে': 'SMTP Host is required',
	'SMTP ইমেইল সেটিংস লোড করা যায়নি': 'Failed to load SMTP email settings',
	'SMTP ইমেইল কনফিগারেশন সফলভাবে সংরক্ষিত হয়েছে!': 'SMTP email configuration saved successfully!',
	'PIN ভেরিফায়েড! যাত্রা শুরু হয়েছে।': 'PIN verified! Trip started.',
	'CSV রিপোর্ট ডাউনলোড শুরু হয়েছে!': 'CSV report download started!',
	'CSV রিপোর্ট ডাউনলোড শুরু হয়েছে!': 'CSV report download started!',
	'AI কো-পাইলট উত্তর দিতে পারেনি': 'AI Copilot could not respond',
	'AI বিবরণ তৈরি করা যায়নি': 'Could not generate AI description',
	'AI বিবরণ তৈরি হয়েছে (লোকাল প্রিভিউ)': 'AI description generated (local preview)',
	'AI রিপ্লাই তৈরি করা যায়নি': 'Could not generate AI reply',
	'AI সার্ভারে যোগাযোগ করতে সমস্যা হয়েছে': 'Failed to communicate with AI server',
	'কাজী প্রাইম সাবস্ক্রিপশন সফলভাবে সক্রিয় হয়েছে! 🎉':
		'KAZI Prime subscription activated successfully! 🎉',
	'আপনার ব্রাউজার GPS সাপোর্ট করে না': 'Your browser does not support GPS',
	'আপনি অফলাইন হয়েছেন': 'You are now offline',
	'আপনি এখন অনলাইন! রাইড রিকোয়েস্ট পাবেন।': 'You are now online! Receiving ride requests.',
	'আপলোড ব্যর্থ হয়েছে': 'Upload failed',
	'ছবি আপলোড হয়েছে!': 'Photo uploaded!',
	'ওয়েবসাইটের ছবিসমূহ সফলভাবে গ্যালারিতে সিঙ্ক করা হয়েছে':
		'Website images synced to gallery successfully',
	'ওয়েবসাইটের মিডিয়া স্ক্যান ও সিঙ্ক করা হচ্ছে...': 'Scanning and syncing website media...'
};

// Common backend English error messages to Bengali
const DICT_EN_TO_BN: Record<string, string> = {
	'Network error': 'নেটওয়ার্ক ত্রুটি — সার্ভারে যোগাযোগ করা যায়নি',
	'Failed to fetch': 'সার্ভারের সাথে সংযোগ স্থাপন করা সম্ভব হয়নি',
	'Internal Server Error': 'সার্ভারে অভ্যন্তরীণ ত্রুটি ঘটেছে',
	Unauthorized: 'অননুমোদিত অ্যাক্সেস — অনুগ্রহ করে পুনরায় লগইন করুন',
	Forbidden: 'এই কাজটি করার অনুমতি আপনার নেই',
	'Not Found': 'অনুরোধকৃত তথ্য পাওয়া যায়নি',
	'Bad Request': 'অনুরোধটি সঠিক নয়',
	'Invalid credentials': 'ভুল মোবাইল নম্বর বা পাসওয়ার্ড',
	'User already exists': 'এই অ্যাকাউন্টটি ইতিমধ্যে বিদ্যমান',
	'Record not found': 'তথ্য পাওয়া যায়নি',
	'Session expired': 'সেশন শেষ হয়েছে — পুনরায় লগইন করুন',
	'Too many requests': 'অতিরিক্ত অনুরোধ পাঠানো হয়েছে — কিছুক্ষণ পর চেষ্টা করুন'
};

// Dynamic patterns for Bengali to English
function matchDynamicBnToEn(text: string): string | null {
	// Quotes pattern: "Item" action
	const quoteMatch = text.match(/^"([^"]+)"\s*(.*)$/);
	if (quoteMatch) {
		const name = quoteMatch[1];
		const rest = quoteMatch[2].trim();

		if (rest.includes('কার্টে যোগ')) return `"${name}" added to cart!`;
		if (rest.includes('মুছে ফেলা') || rest.includes('ডিলিট')) return `"${name}" deleted successfully`;
		if (rest.includes('সংরক্ষিত') || rest.includes('যুক্ত')) return `"${name}" saved successfully!`;
		if (rest.includes('আপডেট')) return `"${name}" updated successfully!`;
		if (rest.includes('ইন-স্টক')) return `"${name}" is now in stock`;
		if (rest.includes('স্টক-আউট')) return `"${name}" marked as out of stock`;
		if (rest.includes('সক্রিয়')) return `"${name}" activated!`;
		if (rest.includes('নিষ্ক্রিয়')) return `"${name}" deactivated`;
		if (rest.includes('ছবি আপডেট')) return `"${name}" image updated!`;
		if (rest.includes('AI বিবরণ')) return `AI description generated for "${name}"!`;
	}

	// Template strings
	if (text.includes('কার্টে যোগ')) {
		const prefix = text.replace(/(সফলভাবে )?কার্টে যোগ (করা )?(হয়েছে|হয়েছে)!?/, '').trim();
		return prefix ? `${prefix} added to cart!` : 'Added to cart!';
	}
	if (text.includes('কপি করা হয়েছে') || text.includes('কপি করা হয়েছে') || text.includes('কপি হয়েছে')) {
		const prefix = text.replace(/(ক্লিপবোর্ডে )?কপি (করা )?(হয়েছে|হয়েছে)!?:?/, '').trim();
		return prefix ? `Copied: ${prefix}` : 'Copied to clipboard!';
	}
	if (text.includes('ডাউনলোড হয়েছে') || text.includes('ডাউনলোড হয়েছে')) {
		const prefix = text.replace(/ডাউনলোড (হয়েছে|হয়েছে)!?/, '').trim();
		return prefix ? `${prefix} downloaded` : 'Downloaded';
	}
	if (text.includes('ক্যাশআউট সম্পন্ন') || text.includes('পে-আউট সম্পন্ন')) {
		return text.replace('ক্যাশআউট সম্পন্ন', 'Cashout completed').replace('পে-আউট সম্পন্ন', 'Payout completed');
	}
	if (text.includes('করা যায়নি') || text.includes('করা যায়নি')) {
		const action = text.replace(/করা (যায়নি|যায়নি)/, '').trim();
		return `Could not complete ${action}`;
	}
	if (text.includes('ব্যর্থ')) {
		return text.replace(/ব্যর্থ( হয়েছে| হয়েছে)?/, 'failed').trim();
	}
	if (text.includes('সফল')) {
		return text.replace(/সফল( হয়েছে| হয়েছে)?!?/, 'successful').trim();
	}

	return null;
}

// Dynamic patterns for English to Bengali
function matchDynamicEnToBn(text: string): string | null {
	if (text.startsWith('Network error')) return 'নেটওয়ার্ক ত্রুটি — সার্ভারে যোগাযোগ করা যায়নি';
	if (text.startsWith('Failed to fetch')) return 'সার্ভারের সাথে সংযোগ স্থাপন করা সম্ভব হয়নি';
	if (text.includes('added to cart')) return text.replace('added to cart', 'কার্টে যোগ করা হয়েছে');
	if (text.includes('deleted successfully')) return text.replace('deleted successfully', 'সফলভাবে মুছে ফেলা হয়েছে');
	if (text.includes('saved successfully')) return text.replace('saved successfully', 'সফলভাবে সংরক্ষিত হয়েছে');
	if (text.includes('updated successfully')) return text.replace('updated successfully', 'সফলভাবে আপডেট হয়েছে');
	if (text.includes('Copied to clipboard')) return 'ক্লিপবোর্ডে কপি করা হয়েছে!';
	return null;
}

const BN_REGEX = /[\u0980-\u09FF]/;

export function localizeToastMessage(msg: unknown): unknown {
	if (typeof msg !== 'string') return msg;
	const trimmed = msg.trim();
	if (!trimmed) return msg;

	const isBn = i18n.isBangla;

	// Handle backend / system bilingual format "<English> | <বাংলা>"
	if (trimmed.includes('|')) {
		const parts = trimmed.split('|').map((s) => s.trim()).filter(Boolean);
		if (parts.length >= 2) {
			const bnPart = parts.find((p) => BN_REGEX.test(p));
			const enPart = parts.find((p) => !BN_REGEX.test(p));
			if (isBn && bnPart) {
				return localizeToastMessage(bnPart);
			} else if (!isBn && enPart) {
				return localizeToastMessage(enPart);
			}
			const fallbackPart = isBn ? parts[parts.length - 1] : parts[0];
			return localizeToastMessage(fallbackPart);
		}
	}

	if (!isBn) {
		// Target language is English
		if (BN_REGEX.test(trimmed)) {
			// Check exact dictionary
			if (DICT_BN_TO_EN[trimmed]) return DICT_BN_TO_EN[trimmed];
			// Check dynamic rules
			const dynamic = matchDynamicBnToEn(trimmed);
			if (dynamic) return dynamic;
			// Clean common Bengali suffixes
			let cleaned = trimmed
				.replace(/সফলভাবে সংরক্ষিত হয়েছে!?/g, 'Saved successfully!')
				.replace(/সফলভাবে আপডেট হয়েছে!?/g, 'Updated successfully!')
				.replace(/সফলভাবে মুছে ফেলা হয়েছে!?/g, 'Deleted successfully!')
				.replace(/কার্টে যোগ হয়েছে!?/g, 'Added to cart!')
				.replace(/ব্যর্থ হয়েছে/g, 'Failed')
				.replace(/ব্যর্থ/g, 'Failed');
			return cleaned;
		}
	} else {
		// Target language is Bengali
		if (!BN_REGEX.test(trimmed)) {
			if (DICT_EN_TO_BN[trimmed]) return DICT_EN_TO_BN[trimmed];
			const dynamic = matchDynamicEnToBn(trimmed);
			if (dynamic) return dynamic;
		}
	}

	return msg;
}

export function localizeToastData(data?: any): any {
	if (!data || typeof data !== 'object') return data;
	if (data.description && typeof data.description === 'string') {
		return {
			...data,
			description: localizeToastMessage(data.description)
		};
	}
	return data;
}

let isPatched = false;

/**
 * Installs transparent global internationalization over `svelte-sonner`'s toast.
 * Whenever `toast.success`, `toast.error`, etc. is called anywhere in the app,
 * the message is automatically translated into the user's active language!
 */
export function installToastI18n() {
	if (typeof window === 'undefined' || isPatched) return;
	isPatched = true;

	const origSuccess = toast.success;
	const origError = toast.error;
	const origWarning = toast.warning;
	const origInfo = toast.info;
	const origMessage = toast.message;
	const origLoading = toast.loading;

	toast.success = (msg: any, data?: any) => {
		return (origSuccess as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.error = (msg: any, data?: any) => {
		return (origError as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.warning = (msg: any, data?: any) => {
		return (origWarning as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.info = (msg: any, data?: any) => {
		return (origInfo as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.message = (msg: any, data?: any) => {
		return (origMessage as any)(localizeToastMessage(msg), localizeToastData(data));
	};

	toast.loading = (msg: any, data?: any) => {
		return (origLoading as any)(localizeToastMessage(msg), localizeToastData(data));
	};
}

/**
 * Universal bilingual toast function for components that prefer explicit dual-language calls
 */
export const notify = {
	success(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.success(text, data);
	},
	error(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.error(text, data);
	},
	warning(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.warning(text, data);
	},
	info(message: string | { bn: string; en: string }, data?: any) {
		const text = typeof message === 'string' ? message : i18n.isBangla ? message.bn : message.en;
		return toast.info(text, data);
	}
};

// Auto-install on client bundle load
if (typeof window !== 'undefined') {
	installToastI18n();
}

