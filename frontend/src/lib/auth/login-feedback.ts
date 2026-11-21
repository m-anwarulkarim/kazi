/**
 * Friendly, bilingual feedback for every sign-in problem.
 *
 * The API answers with a machine `code` (and a bilingual fallback message). The UI never shows
 * raw server text for known problems: it maps the code (or the HTTP status when there is no
 * code) to a short title, one plain sentence and — where useful — a hint about what to do next.
 */

export type FeedbackTone = 'error' | 'warning' | 'info' | 'success';

export interface AuthFeedback {
	tone: FeedbackTone;
	title: string;
	message: string;
	/** What the person can do next. */
	hint?: string;
	/** Machine code, handy for tests and analytics. */
	code?: string;
	/** Primary action button */
	actionLabel?: string;
	actionHref?: string;
	/** Secondary navigation option */
	secondaryLabel?: string;
	secondaryHref?: string;
}

export interface AuthFailureInput {
	status?: number;
	code?: string;
	message?: string;
}

/** Portal a person is trying to enter (changes the wording of "no access"). */
export type AuthAudience = 'customer' | 'admin' | 'merchant' | 'rider';

const pick = (isBangla: boolean, en: string, bn: string) => (isBangla ? bn : en);

/** The server sends "English | বাংলা"; keep only the half that matches the language. */
export function localizeServerMessage(message: string | undefined, isBangla: boolean): string {
	if (!message) return '';
	if (message.includes('|')) {
		const parts = message.split('|').map((s) => s.trim()).filter(Boolean);
		if (parts.length >= 2) {
			const BN_REGEX = /[\u0980-\u09FF]/;
			const bnPart = parts.find((p) => BN_REGEX.test(p));
			const enPart = parts.find((p) => !BN_REGEX.test(p));
			if (isBangla && bnPart) return bnPart;
			if (!isBangla && enPart) return enPart;
			return isBangla ? parts[parts.length - 1] : parts[0];
		}
	}
	return message;
}

export function describeAuthFailure(input: AuthFailureInput, isBangla: boolean): AuthFeedback {
	const { status = 0, code } = input;
	const server = localizeServerMessage(input.message, isBangla);

	switch (code) {
		case 'invalid_credentials':
			return {
				tone: 'error',
				code,
				title: pick(isBangla, "We couldn't sign you in", 'লগইন করা যায়নি'),
				message: pick(isBangla, 'The phone/email or password does not match our records.', 'ফোন/ইমেইল বা পাসওয়ার্ড আমাদের তথ্যের সাথে মিলছে না।'),
				hint: pick(isBangla, 'Check for typos, or use "Forgot password" to reset it.', 'বানান দেখে নিন, অথবা "পাসওয়ার্ড ভুলে গেছেন?" চেপে নতুন পাসওয়ার্ড নিন।')
			};
		case 'account_disabled':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, 'Your account is paused', 'আপনার অ্যাকাউন্ট বন্ধ আছে'),
				message: pick(isBangla, 'This account is currently disabled, so you cannot sign in.', 'এই অ্যাকাউন্টটি এখন বন্ধ থাকায় লগইন করা যাচ্ছে না।'),
				hint: pick(isBangla, 'Please contact support and we will help you get back in.', 'সাপোর্টে যোগাযোগ করুন, আমরা আবার চালু করতে সাহায্য করব।')
			};
		case 'identifier_required':
		case 'validation_error':
			return {
				tone: 'info',
				code,
				title: pick(isBangla, 'Almost there', 'আর একটু বাকি'),
				message: pick(isBangla, 'Please enter your phone number or email, and your password.', 'আপনার ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন।')
			};
		case 'otp_incorrect':
			return {
				tone: 'error',
				code,
				title: pick(isBangla, 'That code is not right', 'কোডটি সঠিক নয়'),
				message: pick(isBangla, 'The verification code does not match.', 'ভেরিফিকেশন কোডটি মিলছে না।'),
				hint: pick(isBangla, 'Check the SMS we sent and type the digits again.', 'আমাদের পাঠানো এসএমএসটি দেখে আবার সঠিক সংখ্যাগুলো দিন।')
			};
		case 'otp_expired':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, 'This code has expired', 'কোডটির মেয়াদ শেষ'),
				message: pick(isBangla, 'Verification codes only work for a couple of minutes.', 'ভেরিফিকেশন কোড মাত্র কয়েক মিনিট কাজ করে।'),
				hint: pick(isBangla, 'Request a new code and try again.', 'নতুন কোড চেয়ে আবার চেষ্টা করুন।')
			};
		case 'otp_rate_limited':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, 'Too many code requests', 'অনেকবার কোড চাওয়া হয়েছে'),
				message: pick(isBangla, 'To keep your account safe we limit how often a code can be sent.', 'আপনার অ্যাকাউন্টের নিরাপত্তার জন্য কোড পাঠানোর সংখ্যা সীমিত।'),
				hint: pick(isBangla, 'Wait a few minutes, then ask for a new code.', 'কয়েক মিনিট অপেক্ষা করে আবার কোড চান।')
			};
		case 'otp_send_failed':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, "We couldn't send the SMS", 'এসএমএস পাঠানো যায়নি'),
				message: pick(isBangla, 'The SMS did not go out just now.', 'এই মুহূর্তে এসএমএস পাঠানো সম্ভব হয়নি।'),
				hint: pick(isBangla, 'Try again shortly, or sign in with your password.', 'একটু পরে আবার চেষ্টা করুন, অথবা পাসওয়ার্ড দিয়ে লগইন করুন।')
			};
		case 'google_auth_failed':
			return {
				tone: 'error',
				code,
				title: pick(isBangla, 'Google sign-in did not finish', 'গুগল লগইন সম্পন্ন হয়নি'),
				message: pick(isBangla, 'We could not confirm your Google account.', 'আপনার গুগল অ্যাকাউন্ট যাচাই করা যায়নি।'),
				hint: pick(isBangla, 'Try again, or sign in with your phone/email and password.', 'আবার চেষ্টা করুন, অথবা ফোন/ইমেইল ও পাসওয়ার্ড দিয়ে লগইন করুন।')
			};
		case 'session_expired':
			return {
				tone: 'info',
				code,
				title: pick(isBangla, 'Your session ended', 'আপনার সেশন শেষ হয়েছে'),
				message: pick(isBangla, 'For your safety you were signed out.', 'নিরাপত্তার জন্য আপনাকে লগআউট করা হয়েছে।'),
				hint: pick(isBangla, 'Please sign in again to continue.', 'চালিয়ে যেতে আবার লগইন করুন।')
			};
		case 'phone_taken':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, 'This number is already registered', 'এই নম্বরটি আগেই নিবন্ধিত'),
				message: pick(isBangla, 'An account with this phone number already exists.', 'এই ফোন নম্বরে আগে থেকেই একটি অ্যাকাউন্ট আছে।'),
				hint: pick(isBangla, 'Sign in instead, or reset your password if you forgot it.', 'নতুন করে না খুলে লগইন করুন, পাসওয়ার্ড ভুলে গেলে রিসেট করুন।')
			};
		case 'email_taken':
			return {
				tone: 'warning',
				code,
				title: pick(isBangla, 'This email is already registered', 'এই ইমেইলটি আগেই নিবন্ধিত'),
				message: pick(isBangla, 'An account with this email already exists.', 'এই ইমেইলে আগে থেকেই একটি অ্যাকাউন্ট আছে।'),
				hint: pick(isBangla, 'Sign in instead, or reset your password if you forgot it.', 'নতুন করে না খুলে লগইন করুন, পাসওয়ার্ড ভুলে গেলে রিসেট করুন।')
			};
		case 'auth_unavailable':
		case 'registration_failed':
			return serverTrouble(isBangla, code);
	}

	// No known code: fall back on what kind of failure it was.
	if (status === 0) {
		return {
			tone: 'warning',
			code: 'network',
			title: pick(isBangla, 'No connection', 'সংযোগ পাওয়া যাচ্ছে না'),
			message: pick(isBangla, 'We could not reach the server.', 'সার্ভারে পৌঁছানো যায়নি।'),
			hint: pick(isBangla, 'Check your internet connection and try again.', 'ইন্টারনেট সংযোগ দেখে আবার চেষ্টা করুন।')
		};
	}
	if (status === 429) {
		return {
			tone: 'warning',
			code: 'rate_limited',
			title: pick(isBangla, 'Slow down a little', 'একটু ধীরে চেষ্টা করুন'),
			message: pick(isBangla, 'Too many attempts in a short time.', 'অল্প সময়ে অনেকবার চেষ্টা করা হয়েছে।'),
			hint: pick(isBangla, 'Wait a minute, then try again.', 'এক মিনিট অপেক্ষা করে আবার চেষ্টা করুন।')
		};
	}
	if (status === 403) {
		return {
			tone: 'warning',
			code: 'forbidden',
			title: pick(isBangla, 'Access was blocked', 'প্রবেশ আটকে দেওয়া হয়েছে'),
			message: pick(isBangla, 'Your request was blocked for security reasons.', 'নিরাপত্তার কারণে আপনার অনুরোধটি আটকে দেওয়া হয়েছে।'),
			hint: pick(isBangla, 'Refresh the page and try again. If it keeps happening, contact support.', 'পেজ রিফ্রেশ করে আবার চেষ্টা করুন। বারবার হলে সাপোর্টে জানান।')
		};
	}
	if (status >= 500) return serverTrouble(isBangla, 'server_error');

	return {
		tone: 'error',
		code: code ?? 'unknown',
		title: pick(isBangla, 'Something went wrong', 'কিছু একটা সমস্যা হয়েছে'),
		message: server || pick(isBangla, 'We could not complete that. Please try again.', 'কাজটি সম্পন্ন করা যায়নি। আবার চেষ্টা করুন।')
	};
}

function serverTrouble(isBangla: boolean, code: string): AuthFeedback {
	return {
		tone: 'warning',
		code,
		title: pick(isBangla, 'We hit a problem on our side', 'আমাদের দিকে একটি সমস্যা হয়েছে'),
		message: pick(isBangla, 'Nothing is wrong with your details.', 'আপনার দেওয়া তথ্যে কোনো সমস্যা নেই।'),
		hint: pick(isBangla, 'Please try again in a moment.', 'একটু পরে আবার চেষ্টা করুন।')
	};
}

/** Empty form fields, before anything is sent. */
export function missingCredentialsFeedback(isBangla: boolean, field: 'both' | 'identifier' | 'password' = 'both'): AuthFeedback {
	const message =
		field === 'identifier'
			? pick(isBangla, 'Enter your phone number or email.', 'আপনার ফোন নম্বর বা ইমেইল দিন।')
			: field === 'password'
				? pick(isBangla, 'Enter your password.', 'আপনার পাসওয়ার্ড দিন।')
				: pick(isBangla, 'Please enter your phone number or email, and your password.', 'আপনার ফোন নম্বর বা ইমেইল এবং পাসওয়ার্ড দিন।');
	return { tone: 'info', code: 'validation_error', title: pick(isBangla, 'Almost there', 'আর একটু বাকি'), message };
}

/** Signed in correctly, but the account has no access to this portal. */
export function portalAccessFeedback(audience: AuthAudience, isBangla: boolean): AuthFeedback {
	if (audience === 'admin') {
		return {
			tone: 'warning',
			code: 'not_admin',
			title: pick(isBangla, 'Admin access required', 'এটি শুধু অ্যাডমিনদের জন্য'),
			message: pick(isBangla, 'Your account does not have administrator access. You have been signed out.', 'আপনার অ্যাকাউন্টে অ্যাডমিন অনুমতি নেই। আপনাকে লগআউট করা হয়েছে।'),
			hint: pick(isBangla, 'Sign in with an administrator account, or return to the main site.', 'অ্যাডমিন অ্যাকাউন্ট দিয়ে লগইন করুন, অথবা মূল সাইটে ফিরে যান।'),
			actionLabel: pick(isBangla, 'Customer Sign In', 'কাস্টমার লগইন'),
			actionHref: '/auth/login',
			secondaryLabel: pick(isBangla, 'Go to Home', 'মূল সাইটে যান'),
			secondaryHref: '/'
		};
	}
	if (audience === 'rider') {
		return {
			tone: 'warning',
			code: 'not_rider',
			title: pick(isBangla, 'No Rider Account Found', 'কোনো রাইডার অ্যাকাউন্ট নেই'),
			message: pick(
				isBangla,
				'No active rider partner profile is linked to these credentials. You have been signed out.',
				'এই ফোন/ইমেইলে কোনো সক্রিয় রাইডার প্রোফাইল নেই। আপনাকে লগআউট করা হয়েছে।'
			),
			hint: pick(
				isBangla,
				'Would you like to deliver with KAZI? Sign up for a rider partner account.',
				'কাজী ফ্লিটে রাইডার হিসেবে যোগ দিতে চান? এখনই নতুন রাইডার অ্যাকাউন্ট তৈরি করুন।'
			),
			actionLabel: pick(isBangla, 'Sign Up as Rider', 'নতুন রাইডার সাইন আপ'),
			actionHref: '/rider/register',
			secondaryLabel: pick(isBangla, 'Customer Sign In', 'কাস্টমার লগইন'),
			secondaryHref: '/auth/login'
		};
	}
	// audience === 'merchant'
	return {
		tone: 'warning',
		code: 'not_merchant',
		title: pick(isBangla, 'No Merchant Account Found', 'কোনো মার্চেন্ট অ্যাকাউন্ট নেই'),
		message: pick(
			isBangla,
			'No active merchant partner profile is linked to these credentials. You have been signed out.',
			'এই ফোন/ইমেইলে কোনো সক্রিয় মার্চেন্ট প্রোফাইল নেই। আপনাকে লগআউট করা হয়েছে।'
		),
		hint: pick(
			isBangla,
			'Would you like to partner your restaurant or store? Register your merchant account.',
			'আপনার রেস্তোরাঁ বা স্টোর রেজিস্টার করতে চান? এখনই মার্চেন্ট হিসেবে সাইন আপ করুন।'
		),
		actionLabel: pick(isBangla, 'Register Merchant Store', 'মার্চেন্ট সাইন আপ'),
		actionHref: '/merchant/register',
		secondaryLabel: pick(isBangla, 'Customer Sign In', 'কাস্টমার লগইন'),
		secondaryHref: '/auth/login'
	};
}

/**
 * Credentials were right, but the account belongs to a different kind of user (e.g. a rider typing
 * into the merchant login). The login page signs the person out again and shows this; nobody is
 * sent on to a page they cannot use.
 */
export function wrongPortalFeedback(audience: 'merchant' | 'rider', role: string | null | undefined, isBangla: boolean): AuthFeedback {
	const own =
		role === 'admin' || role === 'super_admin'
			? pick(isBangla, 'an Admin', 'অ্যাডমিন')
			: role === 'merchant'
				? pick(isBangla, 'a Merchant', 'মার্চেন্ট')
				: role === 'rider' || role === 'driver'
					? pick(isBangla, 'a Rider', 'রাইডার')
					: pick(isBangla, 'a Customer', 'কাস্টমার');
	const here = audience === 'merchant' ? pick(isBangla, 'Merchant', 'মার্চেন্ট') : pick(isBangla, 'Rider', 'রাইডার');

	let actionLabel = pick(isBangla, 'Customer Login', 'কাস্টমার লগইন');
	let actionHref = '/auth/login';
	if (role === 'admin' || role === 'super_admin') {
		actionLabel = pick(isBangla, 'Go to Admin Login', 'অ্যাডমিন লগইন');
		actionHref = '/admin/login';
	} else if (role === 'merchant') {
		actionLabel = pick(isBangla, 'Go to Merchant Login', 'মার্চেন্ট লগইন');
		actionHref = '/merchant/login';
	} else if (role === 'rider' || role === 'driver') {
		actionLabel = pick(isBangla, 'Go to Rider Login', 'রাইডার লগইন');
		actionHref = '/rider/login';
	}

	return {
		tone: 'warning',
		code: 'wrong_portal',
		title: pick(isBangla, `This is the ${here} portal`, `এটি ${here} পোর্টাল`),
		message: pick(
			isBangla,
			`This account is registered as ${own}, so it cannot sign in here. You have been signed out.`,
			`এই অ্যাকাউন্টটি ${own} অ্যাকাউন্ট, তাই এখানে লগইন সম্ভব নয়। আপনাকে লগআউট করা হয়েছে।`
		),
		hint: pick(
			isBangla,
			'Please use the portal matching your account type, or register as a partner.',
			'আপনার অ্যাকাউন্টের ধরন অনুযায়ী সঠিক পোর্টালে যান, অথবা পার্টনার হিসেবে সাইন আপ করুন।'
		),
		actionLabel,
		actionHref,
		secondaryLabel: audience === 'rider' ? pick(isBangla, 'Sign Up as Rider', 'রাইডার সাইন আপ') : pick(isBangla, 'Sign Up as Merchant', 'মার্চেন্ট সাইন আপ'),
		secondaryHref: audience === 'rider' ? '/rider/register' : '/merchant/register'
	};
}
