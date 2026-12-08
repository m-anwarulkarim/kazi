import { t } from '$lib/i18n/index.svelte.js';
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

/** The server sends "English | Bangla"; keep only the half that matches the language. */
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
				title: t('we_couldnt_sign_you_in'),
				message: t('the_phoneemail_or_password_does_not_match_our_reco'),
				hint: t('check_for_typos_or_use_forgot_password_to_reset_it')
			};
		case 'account_disabled':
			return {
				tone: 'warning',
				code,
				title: t('your_account_is_paused'),
				message: t('this_account_is_currently_disabled_so_you_cannot_s'),
				hint: t('please_contact_support_and_we_will_help_you_get_ba')
			};
		case 'identifier_required':
		case 'validation_error':
			return {
				tone: 'info',
				code,
				title: t('almost_there'),
				message: t('please_enter_your_phone_number_or_email_and_your_p')
			};
		case 'otp_incorrect':
			return {
				tone: 'error',
				code,
				title: t('that_code_is_not_right'),
				message: t('the_verification_code_does_not_match'),
				hint: t('check_the_sms_we_sent_and_type_the_digits_again')
			};
		case 'otp_expired':
			return {
				tone: 'warning',
				code,
				title: t('this_code_has_expired'),
				message: t('verification_codes_only_work_for_a_couple_of_minut'),
				hint: t('request_a_new_code_and_try_again')
			};
		case 'otp_rate_limited':
			return {
				tone: 'warning',
				code,
				title: t('too_many_code_requests'),
				message: t('to_keep_your_account_safe_we_limit_how_often_a_cod'),
				hint: t('wait_a_few_minutes_then_ask_for_a_new_code')
			};
		case 'otp_send_failed':
			return {
				tone: 'warning',
				code,
				title: t('we_couldnt_send_the_sms'),
				message: t('the_sms_did_not_go_out_just_now'),
				hint: t('try_again_shortly_or_sign_in_with_your_password')
			};
		case 'google_auth_failed':
			return {
				tone: 'error',
				code,
				title: t('google_signin_did_not_finish'),
				message: t('we_could_not_confirm_your_google_account'),
				hint: t('try_again_or_sign_in_with_your_phoneemail_and_pass')
			};
		case 'session_expired':
			return {
				tone: 'info',
				code,
				title: t('your_session_ended'),
				message: t('for_your_safety_you_were_signed_out'),
				hint: t('please_sign_in_again_to_continue')
			};
		case 'phone_taken':
			return {
				tone: 'warning',
				code,
				title: t('this_number_is_already_registered'),
				message: t('an_account_with_this_phone_number_already_exists'),
				hint: t('sign_in_instead_or_reset_your_password_if_you_forg')
			};
		case 'email_taken':
			return {
				tone: 'warning',
				code,
				title: t('this_email_is_already_registered'),
				message: t('an_account_with_this_email_already_exists'),
				hint: t('sign_in_instead_or_reset_your_password_if_you_forg')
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
			title: t('no_connection'),
			message: t('we_could_not_reach_the_server'),
			hint: t('check_your_internet_connection_and_try_again')
		};
	}
	if (status === 429) {
		return {
			tone: 'warning',
			code: 'rate_limited',
			title: t('slow_down_a_little'),
			message: t('too_many_attempts_in_a_short_time'),
			hint: t('wait_a_minute_then_try_again')
		};
	}
	if (status === 403) {
		return {
			tone: 'warning',
			code: 'forbidden',
			title: t('access_was_blocked'),
			message: t('your_request_was_blocked_for_security_reasons'),
			hint: t('refresh_the_page_and_try_again_if_it_keeps_happeni')
		};
	}
	if (status >= 500) return serverTrouble(isBangla, 'server_error');

	return {
		tone: 'error',
		code: code ?? 'unknown',
		title: t('something_went_wrong'),
		message: server || t('we_could_not_complete_that_please_try_again')
	};
}

function serverTrouble(isBangla: boolean, code: string): AuthFeedback {
	return {
		tone: 'warning',
		code,
		title: t('we_hit_a_problem_on_our_side'),
		message: t('nothing_is_wrong_with_your_details'),
		hint: t('please_try_again_in_a_moment')
	};
}

/** Empty form fields, before anything is sent. */
export function missingCredentialsFeedback(isBangla: boolean, field: 'both' | 'identifier' | 'password' = 'both'): AuthFeedback {
	const message =
		field === 'identifier'
			? t('enter_your_phone_number_or_email')
			: field === 'password'
				? t('enter_your_password')
				: t('please_enter_your_phone_number_or_email_and_your_p');
	return { tone: 'info', code: 'validation_error', title: t('almost_there'), message };
}

/** Signed in correctly, but the account has no access to this portal. */
export function portalAccessFeedback(audience: AuthAudience, isBangla: boolean): AuthFeedback {
	if (audience === 'admin') {
		return {
			tone: 'warning',
			code: 'not_admin',
			title: t('admin_no_access'),
			message: t('your_account_does_not_have_administrator_access_yo'),
			hint: t('sign_in_with_an_administrator_account_or_return_to'),
			actionLabel: t('customer_sign_in'),
			actionHref: '/auth/login',
			secondaryLabel: t('go_to_home'),
			secondaryHref: '/'
		};
	}
	if (audience === 'rider') {
		return {
			tone: 'warning',
			code: 'not_rider',
			title: t('no_rider_account_found'),
			message: t('no_active_rider_partner_profile_is_linked_to_these'),
			hint: t('would_you_like_to_deliver_with_kazi_sign_up_for_a'),
			actionLabel: t('sign_up_as_rider'),
			actionHref: '/rider/register',
			secondaryLabel: t('customer_sign_in'),
			secondaryHref: '/auth/login'
		};
	}
	// audience === 'merchant'
	return {
		tone: 'warning',
		code: 'not_merchant',
		title: t('no_merchant_account_found'),
		message: t('no_active_merchant_partner_profile_is_linked_to_th'),
		hint: t('would_you_like_to_partner_your_restaurant_or_store'),
		actionLabel: t('register_merchant_store'),
		actionHref: '/merchant/register',
		secondaryLabel: t('customer_sign_in'),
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
			? t('an_admin')
			: role === 'merchant'
				? t('a_merchant')
				: role === 'rider' || role === 'driver'
					? t('a_rider')
					: t('a_customer');
	const here = audience === 'merchant' ? t('comm_type_merchant') : t('ord_rider_assigned_label');

	let actionLabel = t('customer_login');
	let actionHref = '/auth/login';
	if (role === 'admin' || role === 'super_admin') {
		actionLabel = t('go_to_admin_login');
		actionHref = '/admin/login';
	} else if (role === 'merchant') {
		actionLabel = t('go_to_merchant_login');
		actionHref = '/merchant/login';
	} else if (role === 'rider' || role === 'driver') {
		actionLabel = t('go_to_rider_login');
		actionHref = '/rider/login';
	}

	return {
		tone: 'warning',
		code: 'wrong_portal',
		title: pick(isBangla, `This is the ${here} portal`, `This is the ${here} portal`),
		message: pick(
			isBangla,
			`This account is registered as ${own}, so it cannot sign in here. You have been signed out.`,
			`This account is a ${own} account, so you cannot sign in here. You have been signed out.`
		),
		hint: t('please_use_the_portal_matching_your_account_type_o'),
		actionLabel,
		actionHref,
		secondaryLabel: audience === 'rider' ? t('sign_up_as_rider') : t('sign_up_as_merchant'),
		secondaryHref: audience === 'rider' ? '/rider/register' : '/merchant/register'
	};
}

/**
 * Show an AuthFeedback item as a toast notification via svelte-sonner.
 */
export function toastAuthFeedback(
	toastApi: {
		error: (msg: string, opts?: any) => any;
		warning: (msg: string, opts?: any) => any;
		info: (msg: string, opts?: any) => any;
		success: (msg: string, opts?: any) => any;
	},
	fb: AuthFeedback,
	navigate?: (href: string) => void
): void {
	const description = fb.hint ? `${fb.message} ${fb.hint}` : fb.message;
	const action =
		fb.actionLabel && fb.actionHref && navigate
			? { label: fb.actionLabel, onClick: () => navigate(fb.actionHref!) }
			: undefined;
	const opts = { description, ...(action ? { action } : {}) };
	if (fb.tone === 'warning') {
		toastApi.warning(fb.title, opts);
	} else if (fb.tone === 'info') {
		toastApi.info(fb.title, opts);
	} else if (fb.tone === 'success') {
		toastApi.success(fb.title, opts);
	} else {
		toastApi.error(fb.title, opts);
	}
}
