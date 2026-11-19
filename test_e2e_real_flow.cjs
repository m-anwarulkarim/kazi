const http = require('http');
const assert = require('assert');

// ── Environment Credentials (DO NOT commit personal passwords) ─────────────
const CREDENTIALS = {
  admin: {
    email: process.env.ADMIN_EMAIL || 'admin@kazi.local',
    password: process.env.ADMIN_PASSWORD || 'Password@123'
  },
  customer: {
    email: process.env.CUSTOMER_EMAIL || 'customer@kazi.local',
    password: process.env.CUSTOMER_PASSWORD || 'Password@123'
  },
  merchant: {
    email: process.env.MERCHANT_EMAIL || 'kacchi@kazi.local',
    password: process.env.MERCHANT_PASSWORD || 'Password@123'
  },
  rider: {
    email: process.env.RIDER_EMAIL || 'rider@kazi.local',
    password: process.env.RIDER_PASSWORD || 'Password@123'
  }
};

function apiCall(options, data) {
  return new Promise((resolve, reject) => {
    const payload = data ? JSON.stringify(data) : null;
    const reqOptions = {
      hostname: 'localhost',
      port: 8000,
      path: options.path,
      method: options.method || 'GET',
      headers: {
        'Content-Type': 'application/json',
        ...(options.token ? { 'Authorization': `Bearer ${options.token}` } : {}),
        ...(payload ? { 'Content-Length': Buffer.byteLength(payload) } : {})
      }
    };

    const req = http.request(reqOptions, (res) => {
      let body = '';
      res.on('data', chunk => body += chunk);
      res.on('end', () => {
        try {
          const parsed = JSON.parse(body);
          resolve({ status: res.statusCode, data: parsed });
        } catch (e) {
          resolve({ status: res.statusCode, raw: body });
        }
      });
    });

    req.on('error', reject);
    if (payload) req.write(payload);
    req.end();
  });
}

async function login(email, password, roleName) {
  const res = await apiCall({ path: '/api/v1/auth/login', method: 'POST' }, { email, password });
  assert.strictEqual(
    res.status, 200,
    `[${roleName}] Login failed for ${email} with status ${res.status}: ${JSON.stringify(res.data || res.raw)}`
  );
  assert.ok(res.data && res.data.success, `[${roleName}] Login response success must be true`);
  assert.ok(res.data.data?.access_token, `[${roleName}] Login response must include access_token`);
  return {
    token: res.data.data.access_token,
    user: res.data.data.user
  };
}

async function run() {
  console.log('====================================================');
  console.log('🚀 RUNNING RIGOROUS E2E FLOW VERIFICATION & ASSERTIONS');
  console.log('====================================================\n');

  // 1. Authenticate all 4 actors using environment variables
  console.log('--- STEP 1: AUTHENTICATION ---');
  const customerAuth = await login(CREDENTIALS.customer.email, CREDENTIALS.customer.password, 'Customer');
  console.log('✅ Customer logged in:', customerAuth.user.full_name, `(${customerAuth.user.id})`);

  const merchantAuth = await login(CREDENTIALS.merchant.email, CREDENTIALS.merchant.password, 'Merchant');
  console.log('✅ Merchant logged in:', merchantAuth.user.full_name, `(${merchantAuth.user.id})`);

  const riderAuth = await login(CREDENTIALS.rider.email, CREDENTIALS.rider.password, 'Rider');
  console.log('✅ Rider logged in:', riderAuth.user.full_name, `(${riderAuth.user.id})`);

  const adminAuth = await login(CREDENTIALS.admin.email, CREDENTIALS.admin.password, 'Admin');
  console.log('✅ Admin logged in:', adminAuth.user.full_name, `(${adminAuth.user.id})\n`);

  // Record initial customer loyalty balance
  let initialLoyaltyPoints = 0;
  const initLoyaltyRes = await apiCall({ path: '/api/v1/loyalty/balance', token: customerAuth.token });
  if (initLoyaltyRes.status === 200 && initLoyaltyRes.data?.data) {
    initialLoyaltyPoints = Number(initLoyaltyRes.data.data.points || initLoyaltyRes.data.data.balance || 0);
  }

  // 2. FOOD ORDER FLOW
  console.log('--- STEP 2: FOOD ORDER FLOW ---');
  const nearbyRes = await apiCall({
    path: '/api/v1/restaurants/nearby?lat=23.7461&lng=90.3742&radius_km=15',
    token: customerAuth.token
  });
  assert.strictEqual(nearbyRes.status, 200, 'nearby restaurants endpoint must return 200');
  const restaurants = nearbyRes.data?.data || [];
  assert.ok(restaurants.length > 0, 'at least one restaurant must exist in database');

  const chosenRest = restaurants.find(r => r.slug === 'kacchi-bhai-dhanmondi') || restaurants[0];
  console.log(`Chosen Restaurant: ${chosenRest.business_name} (${chosenRest.id})`);

  const menuRes = await apiCall({
    path: `/api/v1/restaurants/${chosenRest.id}/menu`,
    token: customerAuth.token
  });
  assert.strictEqual(menuRes.status, 200, 'restaurant menu endpoint must return 200');
  const menuCategories = menuRes.data?.data || [];
  let chosenItem = null;
  for (const cat of menuCategories) {
    const list = cat.products || cat.items || [];
    if (list.length > 0) {
      chosenItem = list[0];
      break;
    }
  }
  assert.ok(chosenItem, `restaurant ${chosenRest.id} must have at least one product in menu`);
  const unitPriceTaka = (chosenItem.price > 1000) ? chosenItem.price / 100 : chosenItem.price;
  console.log(`Chosen Item: ${chosenItem.name} @ ৳${unitPriceTaka}`);

  // Customer places order
  const orderRes = await apiCall({
    path: '/api/v1/orders',
    method: 'POST',
    token: customerAuth.token
  }, {
    merchant_id: chosenRest.id,
    delivery_address: 'House 12, Road 7, Dhanmondi, Dhaka',
    delivery_lat: 23.7461,
    delivery_lng: 90.3742,
    payment_method: process.env.PAYMENT_METHOD || 'bkash',
    items: [
      {
        product_id: chosenItem.id,
        item_name: chosenItem.name,
        quantity: 1,
        unit_price: unitPriceTaka
      }
    ]
  });
  assert.ok([200, 201].includes(orderRes.status), `order creation must succeed, got ${orderRes.status}`);
  assert.ok(orderRes.data?.success, 'order creation response must be success');
  const order = orderRes.data.data;
  assert.ok(order.id, 'order response must include id');
  assert.ok(order.order_number, 'order response must include order_number');
  console.log(`✅ Order Placed: #${order.order_number} (${order.id})`);

  // Fetch full order for PINs
  const orderDetailRes = await apiCall({
    path: `/api/v1/orders/${order.id}`,
    token: customerAuth.token
  });
  assert.strictEqual(orderDetailRes.status, 200, 'order detail must return 200');
  const fullOrder = orderDetailRes.data.data;
  const handoverPin = fullOrder.handover_pin;
  const deliveryOtp = fullOrder.delivery_otp;
  assert.ok(handoverPin, 'handover_pin must be generated');
  assert.ok(deliveryOtp, 'delivery_otp must be generated');

  // Merchant verifies order in list
  const merchantProfileRes = await apiCall({ path: '/api/v1/restaurants/my', token: merchantAuth.token });
  assert.strictEqual(merchantProfileRes.status, 200, 'merchant profile must return 200');
  const merchantProfile = merchantProfileRes.data.data;

  const merchantOrdersRes = await apiCall({
    path: `/api/v1/orders/merchant/${merchantProfile.id}/all?limit=30`,
    token: merchantAuth.token
  });
  assert.strictEqual(merchantOrdersRes.status, 200, 'merchant orders must return 200');
  const foundInMerchant = (merchantOrdersRes.data.data || []).some(o => o.id === order.id);
  assert.ok(foundInMerchant, 'new order must be present in merchant order list');

  // Merchant status transitions: confirmed -> preparing -> ready
  const confRes = await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'confirmed' });
  assert.strictEqual(confRes.status, 200, 'merchant confirmation must succeed');

  const prepRes = await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'preparing' });
  assert.strictEqual(prepRes.status, 200, 'merchant preparing status must succeed');

  const readyRes = await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'ready' });
  assert.strictEqual(readyRes.status, 200, 'merchant ready status must succeed');
  console.log('✅ Merchant updated order: confirmed -> preparing -> ready');

  // Rider goes online
  const dutyRes = await apiCall({
    path: '/api/v1/logistics/drivers/duty',
    method: 'POST',
    token: riderAuth.token
  }, { is_online: true });
  assert.strictEqual(dutyRes.status, 200, 'rider duty toggle must succeed');

  // Rider updates location
  const locRes = await apiCall({
    path: '/api/v1/logistics/drivers/location',
    method: 'POST',
    token: riderAuth.token
  }, { latitude: 23.7465, longitude: 90.3745 });
  assert.strictEqual(locRes.status, 200, 'rider location update must succeed');

  // Rider accepts order
  const acceptRes = await apiCall({
    path: `/api/v1/logistics/drivers/orders/${order.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  assert.strictEqual(acceptRes.status, 200, `rider order accept must return 200, got: ${JSON.stringify(acceptRes.data)}`);

  // Rider verifies kitchen handover PIN
  const handoverRes = await apiCall({
    path: '/api/v1/logistics/orders/verify-handover',
    method: 'POST',
    token: riderAuth.token
  }, { order_id: order.id, pin: handoverPin });
  assert.strictEqual(handoverRes.status, 200, `kitchen handover PIN verification must return 200, got: ${JSON.stringify(handoverRes.data)}`);

  // Rider verifies customer delivery OTP
  const deliverRes = await apiCall({
    path: '/api/v1/logistics/orders/verify-delivery',
    method: 'POST',
    token: riderAuth.token
  }, { order_id: order.id, otp: deliveryOtp });
  assert.strictEqual(deliverRes.status, 200, `delivery OTP verification must return 200, got: ${JSON.stringify(deliverRes.data)}`);

  // Assert order status delivered
  const finalFoodOrder = await apiCall({ path: `/api/v1/orders/${order.id}`, token: customerAuth.token });
  assert.strictEqual(finalFoodOrder.data?.data?.status, 'delivered', 'order status must be delivered');
  console.log('✅ Food Order Completed & Verified as DELIVERED\n');


  // 3. RIDE BOOKING FLOW
  console.log('--- STEP 3: RIDE BOOKING FLOW ---');
  const rideReqRes = await apiCall({
    path: '/api/v1/logistics/rides/request',
    method: 'POST',
    token: customerAuth.token
  }, {
    vehicle_type: 'bike',
    pickup_lat: 23.7512,
    pickup_lng: 90.3742,
    pickup_address: 'Dhanmondi 27, Dhaka',
    dropoff_lat: 23.7925,
    dropoff_lng: 90.4078,
    dropoff_address: 'Gulshan 2, Dhaka',
    payment_method: 'cash'
  });
  assert.ok([200, 201].includes(rideReqRes.status), `ride request must succeed, got ${rideReqRes.status}: ${JSON.stringify(rideReqRes.data)}`);
  const ride = rideReqRes.data.data;
  assert.ok(ride.id, 'ride response must have id');

  // Assert non-zero fare calculation
  const calculatedFare = Number(ride.total_fare || ride.fare_amount || ride.estimated_fare || 0);
  assert.ok(calculatedFare > 0, `ride estimated fare must be > 0, got ${calculatedFare}`);
  console.log(`✅ Ride Booked! ID: ${ride.id} | Fare: ৳${calculatedFare / 100}`);

  // Fetch ride details for safety PIN
  const rideDetailRes = await apiCall({ path: `/api/v1/logistics/rides/${ride.id}`, token: customerAuth.token });
  assert.strictEqual(rideDetailRes.status, 200, 'ride detail must return 200');
  const startPin = rideDetailRes.data?.data?.metadata?.start_pin;
  assert.ok(startPin, 'ride start safety PIN must be generated');

  // Driver accepts ride
  const acceptRideRes = await apiCall({
    path: `/api/v1/logistics/drivers/rides/${ride.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  assert.strictEqual(acceptRideRes.status, 200, `driver ride accept must return 200: ${JSON.stringify(acceptRideRes.data)}`);

  // Driver arrives
  const arrivingRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'driver_arriving' });
  assert.strictEqual(arrivingRes.status, 200, 'driver arriving status update must succeed');

  // Driver starts trip with PIN
  const startTripRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'in_progress', pin: startPin });
  assert.strictEqual(startTripRes.status, 200, 'driver start trip with safety PIN must succeed');

  // Driver completes trip
  const completeTripRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'completed' });
  assert.strictEqual(completeTripRes.status, 200, 'driver complete trip must succeed');
  console.log('✅ Ride Completed & Verified as COMPLETED\n');


  // 4. PARCEL BOOKING FLOW
  console.log('--- STEP 4: PARCEL BOOKING FLOW ---');
  const parcelReqRes = await apiCall({
    path: '/api/v1/verticals/parcels',
    method: 'POST',
    token: customerAuth.token
  }, {
    sender_name: 'Anwarul Karim',
    sender_phone: '01744444444',
    pickup_address: 'House 12, Road 7, Dhanmondi, Dhaka',
    pickup_lat: 23.7461,
    pickup_lng: 90.3742,
    receiver_name: 'Farhan Kabir',
    receiver_phone: '01700077777',
    dropoff_address: 'Sector 7, Uttara, Dhaka',
    dropoff_lat: 23.8682,
    dropoff_lng: 90.4003,
    parcel_category: 'documents',
    weight_kg: 0.5,
    payment_method: 'cod'
  });
  assert.ok([200, 201].includes(parcelReqRes.status), `parcel request must succeed, got ${parcelReqRes.status}: ${JSON.stringify(parcelReqRes.data)}`);
  const parcel = parcelReqRes.data.data;
  assert.ok(parcel.id, 'parcel must have id');
  assert.ok(parcel.tracking_code, 'parcel must have tracking code');

  // Parcel detail for PINs
  const parcelDetailRes = await apiCall({ path: `/api/v1/verticals/parcels/${parcel.id}`, token: customerAuth.token });
  assert.strictEqual(parcelDetailRes.status, 200, 'parcel detail must return 200');
  const pPickupPin = parcelDetailRes.data.data.pickup_pin;
  const pDeliveryOtp = parcelDetailRes.data.data.delivery_otp;
  assert.ok(pPickupPin, 'parcel pickup PIN must exist');
  assert.ok(pDeliveryOtp, 'parcel delivery OTP must exist');

  // Driver accepts parcel
  const acceptParcelRes = await apiCall({
    path: `/api/v1/verticals/drivers/parcels/${parcel.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  assert.strictEqual(acceptParcelRes.status, 200, `driver parcel accept must return 200: ${JSON.stringify(acceptParcelRes.data)}`);

  // Driver picks up
  const pickupParcelRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'picked_up', pin: pPickupPin });
  assert.strictEqual(pickupParcelRes.status, 200, 'driver parcel pickup must succeed');

  // Driver in-transit
  const transitParcelRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'in_transit' });
  assert.strictEqual(transitParcelRes.status, 200, 'driver parcel transit must succeed');

  // Driver delivers
  const deliverParcelRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'delivered', otp: pDeliveryOtp });
  assert.strictEqual(deliverParcelRes.status, 200, 'driver parcel delivery must succeed');
  console.log('✅ Parcel Delivered & Verified as DELIVERED\n');


  // 5. NOTIFICATION & AUDIT VERIFICATION
  console.log('--- STEP 5: NOTIFICATIONS & AUDIT ---');
  const notifRes = await apiCall({ path: '/api/v1/notifications', token: customerAuth.token });
  assert.strictEqual(notifRes.status, 200, 'notifications endpoint must return 200');
  const notifPayload = notifRes.data?.data;
  const notifList = Array.isArray(notifPayload) ? notifPayload : (notifPayload?.notifications || []);
  assert.ok(notifList.length > 0, 'customer must have notifications in history');
  console.log(`✅ Customer Notifications Verified: ${notifList.length} total notifications recorded.`);


  // 6. ADMIN UNIFIED BOOKINGS ASSERTIONS
  console.log('--- STEP 6: ADMIN BOOKINGS ASSERTIONS ---');
  const adminBookingsRes = await apiCall({ path: '/api/v1/admin/bookings?limit=10', token: adminAuth.token });
  assert.strictEqual(adminBookingsRes.status, 200, 'admin bookings must return 200');
  const bData = adminBookingsRes.data?.data;
  assert.ok(bData, 'admin bookings data must exist');
  assert.ok(bData.total > 0, 'admin bookings total must be > 0');
  assert.ok(bData.counts.food > 0, 'food booking count must be > 0');
  assert.ok(bData.counts.ride > 0, 'ride booking count must be > 0');
  assert.ok(bData.counts.parcel > 0, 'parcel booking count must be > 0');

  // Check that all 3 created bookings are in recent list
  const recentItems = bData.items || [];
  const foundFood = recentItems.some(i => i.id === order.id && i.status === 'delivered');
  const foundRide = recentItems.some(i => i.id === ride.id && i.status === 'completed');
  const foundParcel = recentItems.some(i => i.id === parcel.id && i.status === 'delivered');

  assert.ok(foundFood, `Food order ${order.id} must be visible in admin bookings with status delivered`);
  assert.ok(foundRide, `Ride ${ride.id} must be visible in admin bookings with status completed`);
  assert.ok(foundParcel, `Parcel ${parcel.id} must be visible in admin bookings with status delivered`);
  console.log('✅ Admin Unified Bookings Hub confirmed all 3 completed bookings live!');

  console.log('\n====================================================');
  console.log('🎉 ALL ASSERTIONS PASSED (100% End-to-End Success)!');
  console.log('====================================================');
}

run().catch(err => {
  console.error('\n❌ E2E ASSERTION FAILURE:', err);
  process.exit(1);
});
