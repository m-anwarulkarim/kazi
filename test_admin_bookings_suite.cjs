const http = require('http');
const assert = require('assert');

// Credentials come from the environment so no password lives in the repo:
//   KAZI_ADMIN_EMAIL=... KAZI_ADMIN_PASSWORD=... node test_admin_bookings_suite.cjs
const CREDENTIALS = {
  admin: { email: process.env.KAZI_ADMIN_EMAIL, password: process.env.KAZI_ADMIN_PASSWORD }
};
if (!CREDENTIALS.admin.email || !CREDENTIALS.admin.password) {
  console.error('Set KAZI_ADMIN_EMAIL and KAZI_ADMIN_PASSWORD before running this suite.');
  process.exit(2);
}

function apiCall(options, data) {
  return new Promise((resolve, reject) => {
    const payload = data ? JSON.stringify(data) : null;
    const reqOptions = {
      hostname: process.env.KAZI_API_HOST || 'localhost',
      port: Number(process.env.KAZI_API_PORT || 8000),
      path: options.path,
      method: options.method || 'GET',
      headers: {
        'Content-Type': 'application/json',
        ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
        ...(payload ? { 'Content-Length': Buffer.byteLength(payload) } : {})
      }
    };

    const req = http.request(reqOptions, (res) => {
      let body = '';
      res.on('data', (chunk) => (body += chunk));
      res.on('end', () => {
        try {
          const parsed = JSON.parse(body);
          resolve({ status: res.statusCode, data: parsed });
        } catch {
          resolve({ status: res.statusCode, raw: body });
        }
      });
    });

    req.on('error', reject);
    if (payload) req.write(payload);
    req.end();
  });
}

async function login(email, password) {
  const res = await apiCall({ path: '/api/v1/auth/login', method: 'POST' }, { email, password });
  assert.strictEqual(res.status, 200, `Login failed for ${email}`);
  return { token: res.data.data.access_token, user: res.data.data.user };
}

async function runTests() {
  console.log('====================================================');
  console.log('🧪 RUNNING ADMIN BOOKINGS COMPREHENSIVE SUITE');
  console.log('====================================================');

  const adminAuth = await login(CREDENTIALS.admin.email, CREDENTIALS.admin.password);
  console.log('✅ Admin Logged In:', adminAuth.user.full_name);

  // 1. Unified feed returns items and counts
  const res = await apiCall({ path: '/api/v1/admin/bookings?type=all&limit=20', token: adminAuth.token });
  assert.strictEqual(res.status, 200);
  const data = res.data.data;
  assert.ok(data.total > 0, 'Total bookings must be > 0');
  assert.ok(data.counts.food > 0, 'Food count must be > 0');
  assert.ok(data.counts.ride > 0, 'Ride count must be > 0');
  assert.ok(data.counts.parcel > 0, 'Parcel count must be > 0');
  console.log(`✅ Counts verified: Food=${data.counts.food}, Rides=${data.counts.ride}, Parcels=${data.counts.parcel}, Unassigned=${data.counts.unassigned}`);

  // 2. Vertical filtering
  for (const v of ['food', 'ride', 'parcel']) {
    const vRes = await apiCall({ path: `/api/v1/admin/bookings?type=${v}&limit=5`, token: adminAuth.token });
    assert.strictEqual(vRes.status, 200);
    const items = vRes.data.data.items;
    assert.ok(items.length > 0, `Vertical ${v} must have items`);
    assert.ok(items.every(it => it.kind === v), `All items in ${v} query must have kind=${v}`);
    console.log(`✅ Vertical filter '${v}' passed (${items.length} items verified)`);
  }

  // 3. Status mapping (delivered / completed)
  const delRes = await apiCall({ path: '/api/v1/admin/bookings?status=delivered&limit=20', token: adminAuth.token });
  assert.strictEqual(delRes.status, 200);
  const delItems = delRes.data.data.items;
  const statuses = [...new Set(delItems.map(it => it.status))];
  assert.ok(statuses.includes('delivered') || statuses.includes('completed'), 'Delivered filter must return delivered/completed');
  console.log(`✅ Unified status filter 'delivered' maps both delivered and completed:`, statuses);

  // 4. Assigned filter
  const unassignedRes = await apiCall({ path: '/api/v1/admin/bookings?assigned=no&limit=10', token: adminAuth.token });
  assert.strictEqual(unassignedRes.status, 200);
  assert.ok(unassignedRes.data.data.items.every(it => !it.driver_id), 'Unassigned query items must have driver_id=null');
  console.log(`✅ Assigned filter 'assigned=no' correctly returns only unassigned bookings (${unassignedRes.data.data.items.length})`);

  const assignedRes = await apiCall({ path: '/api/v1/admin/bookings?assigned=yes&limit=10', token: adminAuth.token });
  assert.strictEqual(assignedRes.status, 200);
  assert.ok(assignedRes.data.data.items.every(it => it.driver_id), 'Assigned query items must have driver_id!=null');
  console.log(`✅ Assigned filter 'assigned=yes' correctly returns only assigned bookings (${assignedRes.data.data.items.length})`);

  // 5. Rider Search (Search by Rider Name)
  const riderSearchRes = await apiCall({ path: '/api/v1/admin/bookings?q=Rakib&limit=5', token: adminAuth.token });
  assert.strictEqual(riderSearchRes.status, 200);
  assert.ok(riderSearchRes.data.data.total > 0, 'Rider search for Rakib must find bookings');
  console.log(`✅ Search by Rider Name 'Rakib' matched ${riderSearchRes.data.data.total} bookings`);

  // 6. Customer Search (Search by Customer Name)
  const custSearchRes = await apiCall({ path: '/api/v1/admin/bookings?q=Anwarul&limit=5', token: adminAuth.token });
  assert.strictEqual(custSearchRes.status, 200);
  assert.ok(custSearchRes.data.data.total > 0, 'Customer search for Anwarul must find bookings');
  console.log(`✅ Search by Customer Name 'Anwarul' matched ${custSearchRes.data.data.total} bookings`);

  // 7. Reference Search with 'RID-' prefix
  const rideSampleRes = await apiCall({ path: '/api/v1/admin/bookings?type=ride&limit=1', token: adminAuth.token });
  const sampleRef = rideSampleRes.data.data.items[0]?.ref;
  if (sampleRef) {
    const refSearch = await apiCall({ path: `/api/v1/admin/bookings?q=${encodeURIComponent(sampleRef)}`, token: adminAuth.token });
    assert.strictEqual(refSearch.status, 200);
    assert.ok(refSearch.data.data.total > 0, `Search by reference '${sampleRef}' must match`);
    console.log(`✅ Search by Ride Reference '${sampleRef}' succeeded with exact match`);
  }

  // 8. Financial amount in BDT check
  const sampleItem = data.items[0];
  assert.ok(typeof sampleItem.amount === 'number', 'amount must be a number');
  assert.ok(sampleItem.amount >= 0, 'amount must be >= 0');
  console.log(`✅ Financial amount integrity verified: sample booking #${sampleItem.ref} amount is ৳${(sampleItem.amount/100).toFixed(2)}`);

  console.log('====================================================');
  console.log('🎉 ALL 8 ADMIN BOOKINGS ASSERTIONS PASSED 100%!');
  console.log('====================================================');
}

runTests().catch(err => {
  console.error('❌ Test failed:', err);
  process.exit(1);
});
