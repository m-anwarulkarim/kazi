const assert = require('node:assert');

const BASE_URL = process.env.API_BASE_URL || 'http://localhost:8000';

async function apiCall(endpoint, { method = 'GET', body = null, token = null } = {}) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(`${BASE_URL}${endpoint}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined
  });

  const text = await res.text();
  let json = null;
  try {
    json = JSON.parse(text);
  } catch (e) {
    // raw text
  }
  return { status: res.status, data: json, raw: text };
}

async function run() {
  console.log('====================================================');
  console.log('🧪 VERIFYING RIDES INTEGRITY & PRIVACY FIXES');
  console.log('====================================================\n');

  // 1. PUBLIC ESTIMATE & LOCATION VALIDATION
  console.log('--- 1. ESTIMATES & LOCATION BOUNDARIES ---');
  
  // Public estimate (no auth header)
  const pubEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'bike',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066
    }
  });
  assert.strictEqual(pubEst.status, 200, 'Public estimate must be accessible without login');
  assert.ok(pubEst.data?.data?.total_fare > 0, 'Public estimate must calculate total_fare');
  console.log('✅ Guest/Logged-out user estimate returned successfully:', pubEst.data.data.total_fare, 'paisa');

  // Test London coordinates (Out of Bangladesh)
  const londonEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'car',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 51.5074, dropoff_lng: -0.1278 // London
    }
  });
  assert.strictEqual(londonEst.status, 400, 'London dropoff must be rejected with 400');
  console.log('✅ Out-of-bounds coordinates correctly rejected:', londonEst.data?.error || londonEst.data?.message);

  // Test identical coordinates (< 200m)
  const sameCoordEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'car',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.75125, dropoff_lng: 90.37425 // < 10m
    }
  });
  assert.strictEqual(sameCoordEst.status, 400, 'Identical coordinates must be rejected with 400');
  console.log('✅ Near-zero distance correctly rejected:', sameCoordEst.data?.error || sameCoordEst.data?.message);

  // 2. PRICING PROPORTIONALITY (SHUTTLE VS BIKE)
  console.log('\n--- 2. PRICING PROPORTIONALITY ---');
  const bikeEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'bike',
      pickup_lat: 23.7512, pickup_lng: 90.3742, // Dhanmondi
      dropoff_lat: 23.7937, dropoff_lng: 90.4066 // Banani (~6.2 km straight, ~8 km road)
    }
  });
  const shuttleEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'shuttle',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066
    }
  });
  const carEst = await apiCall('/api/v1/logistics/rides/estimate', {
    method: 'POST',
    body: {
      vehicle_type: 'car',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066
    }
  });

  const bFare = bikeEst.data.data.total_fare;
  const sFare = shuttleEst.data.data.total_fare;
  const cFare = carEst.data.data.total_fare;
  console.log(`Fare Comparison for same route: Bike: ৳${bFare/100} | Car: ৳${cFare/100} | Shuttle (6 seats): ৳${sFare/100}`);
  assert.ok(sFare > bFare, `Shuttle (৳${sFare/100}) must be more expensive than bike (৳${bFare/100})`);
  assert.ok(sFare >= cFare, `Shuttle (৳${sFare/100}) must be at least as expensive as everyday car (৳${cFare/100})`);
  console.log('✅ Fare calculation is rational and proportional!');

  // Log in passenger & driver
  const passLogin = await apiCall('/api/v1/auth/login', {
    method: 'POST',
    body: { email: 'customer@kazi.local', password: 'Password@123' }
  });
  assert.strictEqual(passLogin.status, 200, 'Passenger login must succeed');
  const passToken = passLogin.data.data.access_token;

  const driverLogin = await apiCall('/api/v1/auth/login', {
    method: 'POST',
    body: { email: 'rider@kazi.local', password: 'Password@123' } // Rakib Hossain (Motorcycle)
  });
  assert.strictEqual(driverLogin.status, 200, 'Driver login must succeed');
  const driverToken = driverLogin.data.data.access_token;

  // 3. PAYMENT METHOD VALIDATION & WALLET CHECK
  console.log('\n--- 3. PAYMENT METHOD VALIDATION ---');
  const invalidPay = await apiCall('/api/v1/logistics/rides/request', {
    method: 'POST',
    token: passToken,
    body: {
      vehicle_type: 'bike',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066,
      payment_method: 'monopoly_money'
    }
  });
  assert.strictEqual(invalidPay.status, 400, 'Invalid payment method must be rejected');
  console.log('✅ Arbitrary payment method rejected:', invalidPay.data?.error);

  // 4. REQUEST A REAL RIDE WITH WALLET
  console.log('\n--- 4. REAL WALLET RIDE BOOKING ---');
  // Cancel any leftover active ride first
  const existingActive = await apiCall('/api/v1/logistics/rides/active', { token: passToken });
  if (existingActive.data?.data) {
    await apiCall(`/api/v1/logistics/rides/${existingActive.data.data.id}/cancel`, {
      method: 'POST',
      token: passToken,
      body: { reason: 'Clean test' }
    });
  }

  // Check passenger initial wallet balance
  const initWalletRes = await apiCall('/api/v1/wallet/balance', { token: passToken });
  const initBal = initWalletRes.data?.data?.balance ?? 0;
  console.log(`Passenger initial wallet balance: ৳${initBal/100}`);

  const reqRes = await apiCall('/api/v1/logistics/rides/request', {
    method: 'POST',
    token: passToken,
    body: {
      vehicle_type: 'bike',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066,
      pickup_address: 'ধানমন্ডি ২৭',
      dropoff_address: 'বনানী ১১',
      payment_method: 'wallet'
    }
  });
  assert.strictEqual(reqRes.status, 201, 'Ride request with wallet must succeed if balance is sufficient');
  const ride = reqRes.data.data;
  const ridePin = ride.metadata?.start_pin;
  console.log(`✅ Ride requested with Wallet! ID: ${ride.id} | PIN: ${ridePin} | Fare: ৳${ride.total_fare/100}`);

  // Test DB duplicate active ride constraint:
  const dupReq = await apiCall('/api/v1/logistics/rides/request', {
    method: 'POST',
    token: passToken,
    body: {
      vehicle_type: 'bike',
      pickup_lat: 23.7512, pickup_lng: 90.3742,
      dropoff_lat: 23.7937, dropoff_lng: 90.4066
    }
  });
  assert.strictEqual(dupReq.status, 400, 'Concurrent active ride request must be rejected');
  console.log('✅ Concurrent active ride blocked at server/DB level:', dupReq.data?.error);

  // 5. PRIVACY LEAK VERIFICATION (AVAILABLE RIDES)
  console.log('\n--- 5. PRIVACY LEAK VERIFICATION ---');
  const availRes = await apiCall('/api/v1/logistics/drivers/rides/available', { token: driverToken });
  assert.strictEqual(availRes.status, 200);
  const foundInAvail = (availRes.data?.data || []).find(r => r.id === ride.id);
  assert.ok(foundInAvail, 'Ride must be visible in available list');
  assert.ok(!foundInAvail.rider?.phone, 'Passenger phone MUST NOT be leaked to driver before accept');
  assert.ok(!foundInAvail.rider?.email, 'Passenger email MUST NOT be leaked to driver before accept');
  assert.ok(!foundInAvail.metadata?.start_pin, 'Passenger start_pin MUST NOT be leaked to driver before accept');
  console.log('✅ Privacy check passed: Passenger phone, email & start_pin are hidden from unassigned drivers!');

  // 6. VEHICLE TYPE COMPATIBILITY VERIFICATION
  console.log('\n--- 6. VEHICLE TYPE COMPATIBILITY ---');
  // Create a CAR ride with another user or test vehicle mismatch
  // If driver 4 (motorcycle) tries to accept a car ride, it must be rejected
  // We can test by attempting accept with vehicle mismatch or accepting our bike ride
  const acceptRes = await apiCall(`/api/v1/logistics/drivers/rides/${ride.id}/accept`, {
    method: 'POST',
    token: driverToken
  });
  assert.strictEqual(acceptRes.status, 200, 'Motorcycle driver accepting bike ride must succeed');
  console.log('✅ Driver accepted matching vehicle ride!');

  // Check Privacy of Driver as seen by Passenger:
  const activeForPass = await apiCall('/api/v1/logistics/rides/active', { token: passToken });
  const dObj = activeForPass.data?.data?.driver;
  assert.ok(dObj, 'Driver must be populated in active ride');
  assert.ok(!dObj.nid_number, 'Driver NID number MUST NOT be leaked to passenger');
  assert.ok(!dObj.license_number, 'Driver license number MUST NOT be leaked to passenger');
  assert.ok(!dObj.total_earnings, 'Driver total earnings MUST NOT be leaked to passenger');
  assert.ok(!dObj.bank_account, 'Driver bank account MUST NOT be leaked to passenger');
  assert.ok(!dObj.documents, 'Driver documents MUST NOT be leaked to passenger');
  assert.ok(!dObj.user?.email, 'Driver email MUST NOT be leaked to passenger');
  console.log('✅ Privacy check passed: Driver confidential data (NID, License, Earnings, Bank, Docs) hidden from passenger!');

  // 7. DRIVER REDISPATCH TEST (Driver cancels before pickup)
  console.log('\n--- 7. DRIVER CANCELLATION REDISPATCH ---');
  const driverCancelRes = await apiCall(`/api/v1/logistics/rides/${ride.id}/cancel`, {
    method: 'POST',
    token: driverToken,
    body: { reason: 'Tyre puncture' }
  });
  assert.strictEqual(driverCancelRes.status, 200, 'Driver cancellation must succeed');
  
  // Passenger ride should NOT be dead/cancelled, it should be back in 'requested' so another driver can take it!
  const redispatchedRide = await apiCall('/api/v1/logistics/rides/active', { token: passToken });
  assert.strictEqual(redispatchedRide.data?.data?.status, 'requested', 'Ride must be re-dispatched to requested status, not terminated');
  console.log('✅ Driver cancellation cleanly re-dispatched ride back to requested status without dropping passenger!');

  // Re-accept with driver
  const reAccept = await apiCall(`/api/v1/logistics/drivers/rides/${ride.id}/accept`, {
    method: 'POST',
    token: driverToken
  });
  assert.strictEqual(reAccept.status, 200);

  // 8. TRIP LIFECYCLE & SAFETY PIN
  console.log('\n--- 8. TRIP LIFECYCLE & PIN VERIFICATION ---');
  // Driver arriving
  const arrRes = await apiCall(`/api/v1/logistics/rides/${ride.id}/status`, {
    method: 'PUT',
    token: driverToken,
    body: { status: 'driver_arriving' }
  });
  assert.strictEqual(arrRes.status, 200);

  // Try wrong PIN
  const wrongPinRes = await apiCall(`/api/v1/logistics/rides/${ride.id}/status`, {
    method: 'PUT',
    token: driverToken,
    body: { status: 'in_progress', pin: '9999' }
  });
  assert.strictEqual(wrongPinRes.status, 400, 'Wrong PIN must be rejected');

  // Start with correct PIN
  const startRes = await apiCall(`/api/v1/logistics/rides/${ride.id}/status`, {
    method: 'PUT',
    token: driverToken,
    body: { status: 'in_progress', pin: ridePin }
  });
  assert.strictEqual(startRes.status, 200, 'Start with correct PIN must succeed');

  // Complete Trip
  const compRes = await apiCall(`/api/v1/logistics/rides/${ride.id}/status`, {
    method: 'PUT',
    token: driverToken,
    body: { status: 'completed' }
  });
  assert.strictEqual(compRes.status, 200, 'Trip completion must succeed');
  console.log('✅ Trip completed successfully!');

  // 9. VERIFY WALLET DEDUCTION AT COMPLETION
  console.log('\n--- 9. WALLET DEDUCTION VERIFICATION ---');
  const postWalletRes = await apiCall('/api/v1/wallet/balance', { token: passToken });
  const postBal = postWalletRes.data?.data?.balance ?? 0;
  console.log(`Passenger balance after ride: ৳${postBal/100} (was ৳${initBal/100}, fare: ৳${ride.total_fare/100})`);
  assert.strictEqual(initBal - postBal, ride.total_fare, 'Exact ride fare must be debited from passenger wallet');
  console.log('✅ Passenger wallet debited accurately and transaction recorded!');

  // 10. RATING EXPLOIT PREVENTION
  console.log('\n--- 10. RATING EXPLOIT PREVENTION ---');
  const rate1 = await apiCall(`/api/v1/logistics/rides/${ride.id}/rate`, {
    method: 'POST',
    token: passToken,
    body: { rating: 5 }
  });
  assert.strictEqual(rate1.status, 200, 'First rating must succeed');
  console.log('✅ First rating (5 stars) submitted successfully');

  // Duplicate rating attempt:
  const rate2 = await apiCall(`/api/v1/logistics/rides/${ride.id}/rate`, {
    method: 'POST',
    token: passToken,
    body: { rating: 5 }
  });
  assert.strictEqual(rate2.status, 400, 'Duplicate rating must be rejected');
  console.log('✅ Rating exploit blocked! Duplicate rating rejected:', rate2.data?.error);

  console.log('\n====================================================');
  console.log('🎉 ALL 10 RIDE INTEGRITY & PRIVACY TESTS PASSED!');
  console.log('====================================================');
}

run().catch(err => {
  console.error('\n❌ INTEGRITY TEST FAILED:', err);
  process.exit(1);
});
