#!/usr/bin/env node
/**
 * End-to-end check of the "become a merchant / become a rider" flows.
 *
 * Run it ONLY against a throwaway stack (see docs/PARTNER_ONBOARDING.md) because it creates users,
 * applications, stores and notifications.
 *
 * Environment (no secrets are hard-coded):
 *   KAZI_API_BASE        API root, default http://localhost:18000/api/v1
 *   KAZI_ADMIN_EMAIL     an existing admin account of the target stack
 *   KAZI_ADMIN_PASSWORD  its password
 *   KAZI_STORAGE_BASE    the stack's STORAGE_PUBLIC_URL (document URLs must live under it)
 *
 * Exit code 0 = every check passed.
 */
'use strict';

const API = (process.env.KAZI_API_BASE || 'http://localhost:18000/api/v1').replace(/\/$/, '');
const ADMIN_EMAIL = process.env.KAZI_ADMIN_EMAIL;
const ADMIN_PASSWORD = process.env.KAZI_ADMIN_PASSWORD;
const STORAGE = (process.env.KAZI_STORAGE_BASE || '').replace(/\/$/, '');

if (!ADMIN_EMAIL || !ADMIN_PASSWORD || !STORAGE) {
  console.error('Set KAZI_ADMIN_EMAIL, KAZI_ADMIN_PASSWORD and KAZI_STORAGE_BASE (see header of this file).');
  process.exit(2);
}

let passed = 0;
let failed = 0;
function check(ok, label, detail = '') {
  console.log(`${ok ? 'PASS' : 'FAIL'}  ${label}${detail ? `  [${detail}]` : ''}`);
  ok ? passed++ : failed++;
}

async function call(method, path, body, token) {
  const res = await fetch(API + path, {
    method,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {})
    },
    body: body ? JSON.stringify(body) : undefined
  });
  let json = null;
  try {
    json = await res.json();
  } catch {
    /* non-JSON body */
  }
  return { status: res.status, body: json, data: json && json.data, code: json && json.error && json.error.code };
}

const stamp = Date.now().toString();
let personSeq = 0;
// A unique point inside Dhaka per run, so repeated runs never crowd each other out of /nearby.
const STORE_LAT = Number((23.6 + (Number(stamp.slice(-4)) % 1000) / 10000).toFixed(6));
const STORE_LNG = Number((90.3 + (Number(stamp.slice(-7, -3)) % 1000) / 10000).toFixed(6));
function newPerson(tag) {
  personSeq += 1;
  // 0171 + 7 digits = 11 digits; the last two digits are the per-run sequence so every person is unique.
  const tail = stamp.slice(-5) + String(personSeq).padStart(2, '0');
  return {
    full_name: `E2E ${tag} ${stamp.slice(-5)}`,
    phone: `0171${tail}`,
    email: `e2e_${tag}_${stamp}@example.test`,
    password: `E2e-${stamp}-Pw!`
  };
}

async function registerAndLogin(person, extra = {}) {
  const reg = await call('POST', '/auth/register', { ...person, ...extra });
  const login = await call('POST', '/auth/login', { email: person.email, password: person.password });
  return { reg, token: login.data && login.data.access_token, user: login.data && login.data.user };
}

const DOCS_MERCHANT = ['trade_license', 'nid_front', 'nid_back'];
const DOCS_RIDER = ['nid_front', 'nid_back', 'license', 'vehicle_photo', 'selfie'];

async function notificationsOf(token, type) {
  const r = await call('GET', '/notifications?limit=50', null, token);
  const list = Array.isArray(r.data) ? r.data : (r.data && (r.data.notifications || r.data.items)) || [];
  return list.filter((n) => n.type === type);
}

async function main() {
  const admin = await call('POST', '/auth/login', { email: ADMIN_EMAIL, password: ADMIN_PASSWORD });
  const adminToken = admin.data && admin.data.access_token;
  check(!!adminToken, 'admin can log in');
  if (!adminToken) return;

  // ── Negative: registration never grants a role ─────────────────────────────
  const sneaky = newPerson('sneaky');
  const sn = await registerAndLogin(sneaky, { role: 'super_admin' });
  check(sn.reg.status === 201, 'register with role=super_admin is accepted as a normal sign-up', `${sn.reg.status}`);
  check(sn.user && sn.user.role === 'customer', 'role=super_admin is ignored — user is a customer', sn.user && sn.user.role);
  const adminOnly = await call('GET', '/admin/orders', null, sn.token);
  check(adminOnly.status === 401 || adminOnly.status === 403, 'that user cannot reach admin APIs', `${adminOnly.status}`);

  const dup = await call('POST', '/auth/register', { ...newPerson('dup'), phone: sneaky.phone });
  check(dup.status === 409 && dup.code === 'phone_taken', 'duplicate phone → 409 phone_taken', `${dup.status} ${dup.code}`);

  // ── MERCHANT ────────────────────────────────────────────────────────────────
  console.log('\n== Merchant journey');
  const m = newPerson('merchant');
  const mu = await registerAndLogin(m);
  check(!!mu.token && mu.user.role === 'customer', 'merchant applicant registers as customer');
  const storeName = `E2E Kitchen ${stamp.slice(-6)}`;
  const apply = await call(
    'POST',
    '/restaurants/onboarding',
    {
      business_name: storeName,
      business_type: 'restaurant',
      store_phone: m.phone,
      full_address: 'Road 27, Dhanmondi, Dhaka',
      latitude: STORE_LAT,
      longitude: STORE_LNG
    },
    mu.token
  );
  check(apply.status < 300, 'merchant application submitted', `${apply.status} ${apply.code || ''}`);
  const noCoords = await call(
    'POST',
    '/restaurants/onboarding',
    { business_name: 'No Location', business_type: 'restaurant', store_phone: m.phone, full_address: 'x' },
    (await registerAndLogin(newPerson('m2'))).token
  );
  check(noCoords.status === 400, 'application without a store location is refused', `${noCoords.status} ${noCoords.code}`);

  const mStatus = await call('GET', '/restaurants/onboarding/status', null, mu.token);
  const appId = mStatus.data && mStatus.data.id;
  check(!!appId, 'status endpoint returns the application', mStatus.data && mStatus.data.status);

  let r = await call('POST', '/restaurants/onboarding/review', { application_id: appId, action: 'approve' }, adminToken);
  check(r.status === 409 && r.code === 'documents_missing', 'approve without documents refused (documents_missing)', `${r.status} ${r.code}`);
  r = await call('POST', '/restaurants/onboarding/review', { application_id: appId, action: 'reject' }, adminToken);
  check(r.status === 400 && r.code === 'reason_required', 'reject without a reason refused (reason_required)', `${r.status} ${r.code}`);
  r = await call('POST', '/restaurants/onboarding/review', { application_id: appId, action: 'approve' }, mu.token);
  check(r.status === 403, 'the applicant cannot approve their own application', `${r.status}`);

  r = await call('POST', '/restaurants/onboarding/submit', {}, mu.token);
  check(r.status === 409 && r.code === 'documents_missing', 'submit for review without documents refused (documents_missing)', `${r.status} ${r.code}`);
  r = await call('POST', '/restaurants/onboarding/docs', { doc_type: 'trade_license', file_url: 'https://evil.example.test/x.jpg' }, mu.token);
  check(r.status === 400 && r.code === 'invalid_file_url', 'merchant document from a foreign host refused (invalid_file_url)', `${r.status} ${r.code}`);

  for (const doc of DOCS_MERCHANT) {
    const up = await call('POST', '/restaurants/onboarding/docs', { doc_type: doc, file_url: `${STORAGE}/onboarding/e2e-${doc}.jpg` }, mu.token);
    if (up.status >= 300) check(false, `upload ${doc}`, `${up.status} ${up.code}`);
  }
  const afterMDocs = await call('GET', '/restaurants/onboarding/status', null, mu.token);
  check(afterMDocs.data && afterMDocs.data.status === 'documents_uploaded', 'uploading all documents does NOT submit the application (documents_uploaded)', afterMDocs.data && afterMDocs.data.status);
  r = await call('POST', '/restaurants/onboarding/submit', {}, mu.token);
  check(r.status === 200 && r.data && r.data.status === 'under_review', 'submit for review moves the application to under_review', `${r.status} ${r.data && r.data.status}`);
  r = await call('POST', '/restaurants/onboarding/submit', {}, mu.token);
  check(r.status === 200 && r.data && r.data.status === 'under_review', 'second submit is idempotent', `${r.status}`);
  r = await call('POST', '/restaurants/onboarding/docs', { doc_type: 'nid_back', file_url: `${STORAGE}/onboarding/e2e-nid_back-v2.jpg` }, mu.token);
  const stillReview = await call('GET', '/restaurants/onboarding/status', null, mu.token);
  check(r.status < 300 && stillReview.data && stillReview.data.status === 'under_review', 'replacing a document keeps the application under_review', stillReview.data && stillReview.data.status);
  r = await call('POST', '/restaurants/onboarding/review', { application_id: appId, action: 'approve' }, adminToken);
  check(r.status < 300, 'approve with documents succeeds', `${r.status} ${r.code || ''}`);
  r = await call('POST', '/restaurants/onboarding/review', { application_id: appId, action: 'approve' }, adminToken);
  check(r.status < 500, 'second approve does not crash (idempotent)', `${r.status}`);

  const relog = await call('POST', '/auth/login', { email: m.email, password: m.password });
  const mToken = relog.data && relog.data.access_token;
  check(relog.data && relog.data.user && relog.data.user.role === 'merchant', 'after approval the user has the merchant role');
  const my = await call('GET', '/restaurants/my', null, mToken);
  check(my.status === 200 && my.data && my.data.id, '/restaurants/my works for the new merchant', `${my.status}`);
  const near = await call('GET', `/restaurants/nearby?lat=${STORE_LAT}&lng=${STORE_LNG}&radius_km=1&limit=50`, null, mToken);
  const nearList = Array.isArray(near.data) ? near.data : (near.data && (near.data.restaurants || near.data.items)) || [];
  check(nearList.some((x) => x.business_name === storeName || x.id === (my.data && my.data.id)), 'the new store appears in /restaurants/nearby', `${nearList.length} results`);
  const mNotes = await notificationsOf(mu.token, 'merchant_application_update');
  check(mNotes.length >= 1, 'applicant received an application notification', `${mNotes.length}`);

  // ── Merchant rejection → re-apply ──────────────────────────────────────────
  const m3 = newPerson('merchant3');
  const mu3 = await registerAndLogin(m3);
  const body3 = { business_name: `E2E Reject ${stamp.slice(-5)}`, business_type: 'restaurant', store_phone: m3.phone, full_address: 'Mirpur, Dhaka', latitude: 23.8, longitude: 90.37 };
  await call('POST', '/restaurants/onboarding', body3, mu3.token);
  const id3 = (await call('GET', '/restaurants/onboarding/status', null, mu3.token)).data.id;
  r = await call('POST', '/restaurants/onboarding/review', { application_id: id3, action: 'reject', reason: 'Trade licence photo is unreadable' }, adminToken);
  check(r.status < 300, 'reject with a reason succeeds', `${r.status}`);
  const rej = await call('GET', '/restaurants/onboarding/status', null, mu3.token);
  check(rej.data && rej.data.rejection_reason === 'Trade licence photo is unreadable', 'status exposes the rejection reason');
  const re = await call('POST', '/restaurants/onboarding', body3, mu3.token);
  check(re.status < 300, 're-application after rejection is allowed', `${re.status} ${re.code || ''}`);

  // ── RIDER ───────────────────────────────────────────────────────────────────
  console.log('\n== Rider journey');
  const d = newPerson('rider');
  const du = await registerAndLogin(d);
  const cities = await call('GET', '/logistics/cities', null, du.token);
  const cityList = Array.isArray(cities.data) ? cities.data : [];
  const cityId = cityList[0] && cityList[0].id;
  const bad = await call('POST', '/logistics/onboarding/apply', { vehicle_type: 'rocket' }, du.token);
  check(bad.status === 400 && bad.code === 'invalid_vehicle_type', 'unknown vehicle type → invalid_vehicle_type', `${bad.status} ${bad.code}`);
  const badNid = await call('POST', '/logistics/onboarding/apply', { vehicle_type: 'motorcycle', vehicle_number: 'DHAKA METRO-LA 12-3456', nid_number: '123' }, du.token);
  check(badNid.status === 400 && badNid.code === 'invalid_nid', 'short NID → invalid_nid', `${badNid.status} ${badNid.code}`);
  const expired = await call('POST', '/logistics/onboarding/apply', { vehicle_type: 'motorcycle', vehicle_number: 'DHAKA METRO-LA 12-3456', license_expiry: '2001-01-01' }, du.token);
  check(expired.status === 400 && expired.code === 'license_expired', 'expired licence → license_expired', `${expired.status} ${expired.code}`);

  const future = new Date(Date.now() + 365 * 864e5).toISOString().slice(0, 10);
  const dApply = await call(
    'POST',
    '/logistics/onboarding/apply',
    { vehicle_type: 'motorcycle', vehicle_number: `dhaka metro-la ${stamp.slice(-6)}`, license_number: 'DL-E2E-1', license_expiry: future, nid_number: `19${stamp.slice(-8)}`, city_id: cityId },
    du.token
  );
  check(dApply.status < 300, 'rider application submitted', `${dApply.status} ${dApply.code || ''}`);

  const foreign = await call('POST', '/logistics/onboarding/upload-doc', { doc_type: 'nid_front', file_url: 'https://evil.example.test/x.jpg' }, du.token);
  check(foreign.status === 400 && foreign.code === 'invalid_file_url', 'document from a foreign host refused (invalid_file_url)', `${foreign.status} ${foreign.code}`);
  const badType = await call('POST', '/logistics/onboarding/upload-doc', { doc_type: 'passport', file_url: `${STORAGE}/onboarding/p.jpg` }, du.token);
  check(badType.status === 400 && badType.code === 'doc_type_invalid', 'unknown document type refused (doc_type_invalid)', `${badType.status} ${badType.code}`);

  const dStatus = await call('GET', '/logistics/onboarding/status', null, du.token);
  const dId = dStatus.data && dStatus.data.id;
  r = await call('POST', '/logistics/onboarding/review', { application_id: dId, action: 'approve' }, adminToken);
  check(r.status === 409 && r.code === 'documents_missing', 'rider approve without documents refused', `${r.status} ${r.code}`);
  r = await call('POST', '/logistics/onboarding/review', { application_id: dId, action: 'reject' }, adminToken);
  check(r.status === 400 && r.code === 'reason_required', 'rider reject without reason refused', `${r.status} ${r.code}`);

  r = await call('POST', '/logistics/onboarding/submit', {}, du.token);
  check(r.status === 409 && r.code === 'documents_missing', 'rider submit for review without documents refused (documents_missing)', `${r.status} ${r.code}`);

  for (const doc of DOCS_RIDER) {
    const up = await call('POST', '/logistics/onboarding/upload-doc', { doc_type: doc, file_url: `${STORAGE}/onboarding/e2e-rider-${doc}.jpg` }, du.token);
    if (up.status >= 300) check(false, `upload rider ${doc}`, `${up.status} ${up.code}`);
  }
  const afterDocs = await call('GET', '/logistics/onboarding/status', null, du.token);
  check(afterDocs.data && Array.isArray(afterDocs.data.missing) && afterDocs.data.missing.length === 0, 'no documents missing after all uploads');
  check(afterDocs.data && afterDocs.data.status === 'documents_uploaded', 'uploading all rider documents does NOT submit the application (documents_uploaded)', afterDocs.data && afterDocs.data.status);
  r = await call('POST', '/logistics/onboarding/submit', {}, du.token);
  check(r.status === 200 && r.data && r.data.status === 'under_review', 'rider submit for review moves the application to under_review', `${r.status} ${r.data && r.data.status}`);
  r = await call('POST', '/logistics/onboarding/submit', {}, du.token);
  check(r.status === 200 && r.data && r.data.status === 'under_review', 'rider second submit is idempotent', `${r.status}`);
  r = await call('POST', '/logistics/onboarding/review', { application_id: dId, action: 'approve' }, adminToken);
  check(r.status < 300, 'rider approve with documents succeeds', `${r.status} ${r.code || ''}`);

  const dRelog = await call('POST', '/auth/login', { email: d.email, password: d.password });
  const dToken = dRelog.data && dRelog.data.access_token;
  check(dRelog.data && dRelog.data.user && dRelog.data.user.role === 'driver', 'after approval the user has the driver role');
  const prof = await call('GET', '/logistics/drivers/profile', null, dToken);
  check(prof.status === 200, '/logistics/drivers/profile works for the new rider', `${prof.status}`);
  check(prof.data && prof.data.nid_verified !== true, 'nid_verified stays false unless the admin sets it explicitly');
  const dNotes = await notificationsOf(du.token, 'rider_application_update');
  check(dNotes.length >= 1, 'rider applicant received an application notification', `${dNotes.length}`);

  console.log(`\nRESULT: ${passed} passed, ${failed} failed`);
}

main()
  .catch((e) => {
    console.error(e);
    failed++;
  })
  .finally(() => process.exit(failed === 0 ? 0 : 1));
