export function isPasskeySupported(): boolean {
	return (
		typeof window !== 'undefined' &&
		typeof window.PublicKeyCredential !== 'undefined' &&
		typeof navigator !== 'undefined' &&
		!!navigator.credentials
	);
}

function b64uToBuf(b64u: string): ArrayBuffer {
	const pad = '='.repeat((4 - (b64u.length % 4)) % 4);
	const base64 = (b64u + pad).replace(/-/g, '+').replace(/_/g, '/');
	const raw = atob(base64);
	const buf = new Uint8Array(raw.length);
	for (let i = 0; i < raw.length; i++) buf[i] = raw.charCodeAt(i);
	return buf.buffer;
}

function bufToB64u(buf: ArrayBuffer | Uint8Array): string {
	const bytes = buf instanceof Uint8Array ? buf : new Uint8Array(buf);
	let str = '';
	for (let i = 0; i < bytes.length; i++) str += String.fromCharCode(bytes[i]);
	return btoa(str).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export async function createBrowserPasskey(opts: any) {
	if (!isPasskeySupported()) {
		throw new Error('আপনার ব্রাউজার বা ডিভাইস Passkey সাপোর্ট করে না');
	}
	const publicKey: PublicKeyCredentialCreationOptions = {
		...opts,
		challenge: b64uToBuf(opts.challenge),
		user: {
			...opts.user,
			id: b64uToBuf(opts.user.id)
		},
		excludeCredentials: Array.isArray(opts.excludeCredentials)
			? opts.excludeCredentials.map((c: any) => ({ ...c, id: b64uToBuf(c.id) }))
			: []
	};

	const cred = (await navigator.credentials.create({ publicKey })) as PublicKeyCredential | null;
	if (!cred) throw new Error('Passkey creation cancelled');

	const resp = cred.response as AuthenticatorAttestationResponse;
	const spkiBuf = typeof resp.getPublicKey === 'function' ? resp.getPublicKey() : null;
	if (!spkiBuf) {
		throw new Error('Browser did not expose SPKI public key (use modern Chrome/Edge/Safari)');
	}
	const transports = typeof resp.getTransports === 'function' ? resp.getTransports() : [];

	return {
		credential_id: cred.id || bufToB64u(cred.rawId),
		public_key: bufToB64u(spkiBuf),
		client_data_json: bufToB64u(resp.clientDataJSON),
		transports
	};
}

export async function getBrowserPasskeyAssertion(opts: any) {
	if (!isPasskeySupported()) {
		throw new Error('আপনার ব্রাউজার বা ডিভাইস Passkey সাপোর্ট করে না');
	}
	const publicKey: PublicKeyCredentialRequestOptions = {
		...opts,
		challenge: b64uToBuf(opts.challenge),
		allowCredentials: Array.isArray(opts.allowCredentials)
			? opts.allowCredentials.map((c: any) => ({ ...c, id: b64uToBuf(c.id) }))
			: []
	};

	const cred = (await navigator.credentials.get({ publicKey })) as PublicKeyCredential | null;
	if (!cred) throw new Error('Passkey sign-in cancelled');

	const resp = cred.response as AuthenticatorAssertionResponse;
	return {
		credential_id: cred.id || bufToB64u(cred.rawId),
		client_data_json: bufToB64u(resp.clientDataJSON),
		authenticator_data: bufToB64u(resp.authenticatorData),
		signature: bufToB64u(resp.signature)
	};
}
