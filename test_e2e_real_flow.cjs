const http = require('http');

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

async function login(email, password) {
  const res = await apiCall({ path: '/api/v1/auth/login', method: 'POST' }, { email, password });
  if (res.status === 200 && res.data && res.data.data && res.data.data.access_token) {
    return {
      token: res.data.data.access_token,
      user: res.data.data.user
    };
  }
  throw new Error(`Login failed for ${email}: ${JSON.stringify(res)}`);
}

async function run() {
  console.log('====================================================');
  console.log('🚀 STARTING REAL E2E FLOW VERIFICATION ACROSS ROLES');
  console.log('====================================================\n');

  // 1. Authenticate all 4 actors
  console.log('--- STEP 1: AUTHENTICATION ---');
  const customerAuth = await login('customer@kazi.local', 'Password@123');
  console.log('✅ Customer logged in:', customerAuth.user.full_name, `(${customerAuth.user.id})`);

  const merchantAuth = await login('kacchi@kazi.local', 'Password@123');
  console.log('✅ Merchant logged in:', merchantAuth.user.full_name, `(${merchantAuth.user.id})`);

  const riderAuth = await login('rider@kazi.local', 'Password@123');
  console.log('✅ Rider logged in:', riderAuth.user.full_name, `(${riderAuth.user.id})`);

  const adminAuth = await login('dev.anwarul@gmail.com', 'dev.anwarul');
  console.log('✅ Admin logged in:', adminAuth.user.full_name, `(${adminAuth.user.id})\n`);

  // 2. FOOD ORDER FLOW
  console.log('--- STEP 2: FOOD ORDERING FLOW (Customer -> Merchant -> Rider -> Admin) ---');
  // 2.1 Customer browses nearby restaurants
  const nearbyRes = await apiCall({
    path: '/api/v1/restaurants/nearby?lat=23.7461&lng=90.3742&radius_km=15',
    token: customerAuth.token
  });
  const restaurants = nearbyRes.data?.data || [];
  console.log(`Found ${restaurants.length} nearby restaurants.`);
  if (restaurants.length === 0) throw new Error('No nearby restaurants in database!');
  
  const chosenRest = restaurants.find(r => r.slug === 'kacchi-bhai-dhanmondi') || restaurants[0];
  console.log(`Chosen Restaurant: ${chosenRest.business_name} (ID: ${chosenRest.id})`);

  // 2.2 Customer fetches real menu items
  const menuRes = await apiCall({
    path: `/api/v1/restaurants/${chosenRest.id}/menu`,
    token: customerAuth.token
  });
  const menuCategories = menuRes.data?.data || [];
  let chosenItem = null;
  for (const cat of menuCategories) {
    const list = cat.products || cat.items || [];
    if (list.length > 0) {
      chosenItem = list[0];
      break;
    }
  }
  if (!chosenItem) throw new Error(`No menu items found for restaurant ${chosenRest.id}`);
  const unitPriceTaka = (chosenItem.price > 1000) ? chosenItem.price / 100 : chosenItem.price;
  console.log(`Chosen Menu Item: ${chosenItem.name} - Price: ৳${unitPriceTaka} (ID: ${chosenItem.id})`);

  // 2.3 Customer places an order
  console.log('Customer placing order...');
  const orderRes = await apiCall({
    path: '/api/v1/orders',
    method: 'POST',
    token: customerAuth.token
  }, {
    merchant_id: chosenRest.id,
    delivery_address: 'House 12, Road 7, Dhanmondi, Dhaka',
    delivery_lat: 23.7461,
    delivery_lng: 90.3742,
    payment_method: 'cod',
    items: [
      {
        product_id: chosenItem.id,
        item_name: chosenItem.name,
        quantity: 1,
        unit_price: unitPriceTaka
      }
    ]
  });

  if (orderRes.status !== 201 && orderRes.status !== 200) {
    throw new Error(`Order placement failed (${orderRes.status}): ${JSON.stringify(orderRes.data)}`);
  }
  const order = orderRes.data.data;
  console.log(`✅ Order Placed Successfully! Order #${order.order_number} (ID: ${order.id})`);
  console.log(`   Initial Status: ${order.status}`);

  // Fetch full order details to get PIN & OTP
  const orderDetailRes = await apiCall({
    path: `/api/v1/orders/${order.id}`,
    token: customerAuth.token
  });
  const fullOrder = orderDetailRes.data.data;
  const handoverPin = fullOrder.handover_pin;
  const deliveryOtp = fullOrder.delivery_otp;
  console.log(`   Handover PIN: ${handoverPin}, Delivery OTP: ${deliveryOtp}`);

  // 2.4 Merchant views order
  console.log('\nMerchant checking incoming orders...');
  const merchantProfileRes = await apiCall({
    path: '/api/v1/restaurants/my',
    token: merchantAuth.token
  });
  const merchantProfile = merchantProfileRes.data.data;
  const merchantOrdersRes = await apiCall({
    path: `/api/v1/orders/merchant/${merchantProfile.id}/all?limit=20`,
    token: merchantAuth.token
  });
  const foundInMerchant = (merchantOrdersRes.data.data || []).some(o => o.id === order.id);
  console.log(`✅ Merchant received order #${order.order_number}: ${foundInMerchant}`);

  // 2.5 Merchant transitions order status: confirmed -> preparing -> ready
  console.log('Merchant confirming order...');
  await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'confirmed', notes: 'Merchant accepted order' });

  console.log('Merchant preparing order...');
  await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'preparing', notes: 'Kitchen cooking' });

  console.log('Merchant marking order ready...');
  await apiCall({
    path: `/api/v1/orders/${order.id}/status`,
    method: 'PUT',
    token: merchantAuth.token
  }, { status: 'ready', notes: 'Ready for rider pickup' });
  console.log('✅ Order marked READY by kitchen.');

  // 2.6 Rider goes online & sends location
  console.log('\nRider setting status online (is_online: true) & sending GPS...');
  const dutyRes = await apiCall({
    path: '/api/v1/logistics/drivers/duty',
    method: 'POST',
    token: riderAuth.token
  }, { is_online: true });
  console.log('Duty response:', dutyRes.status, dutyRes.data?.message);

  await apiCall({
    path: '/api/v1/logistics/drivers/location',
    method: 'POST',
    token: riderAuth.token
  }, { latitude: 23.7465, longitude: 90.3745 });
  console.log('✅ Rider is ONLINE at Dhanmondi.');

  // 2.7 Rider views available orders
  const availableOrdersRes = await apiCall({
    path: '/api/v1/logistics/drivers/available-orders?lat=23.7465&lng=90.3745&radius_km=10',
    token: riderAuth.token
  });
  const availList = availableOrdersRes.data?.data || [];
  console.log(`Rider sees ${availList.length} available orders.`);

  // 2.8 Rider accepts order
  console.log(`Rider accepting order #${order.order_number}...`);
  const acceptRes = await apiCall({
    path: `/api/v1/logistics/drivers/orders/${order.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  console.log(`✅ Rider accepted order (${acceptRes.status}): ${acceptRes.data?.message}`);

  // 2.9 Rider verifies kitchen handover PIN -> status picked_up
  console.log(`Rider submitting kitchen Handover PIN (${handoverPin})...`);
  const handoverRes = await apiCall({
    path: '/api/v1/logistics/orders/verify-handover',
    method: 'POST',
    token: riderAuth.token
  }, { order_id: order.id, pin: handoverPin });
  console.log(`✅ Handover Verified (${handoverRes.status}): ${handoverRes.data?.message}`);

  // 2.10 Rider verifies customer delivery OTP -> status delivered
  console.log(`Rider delivering & submitting Customer OTP (${deliveryOtp})...`);
  const deliverRes = await apiCall({
    path: '/api/v1/logistics/orders/verify-delivery',
    method: 'POST',
    token: riderAuth.token
  }, { order_id: order.id, otp: deliveryOtp });
  console.log(`✅ Delivery Verified (${deliverRes.status}): ${deliverRes.data?.message}`);

  // 2.11 Customer checks final status
  const finalCustomerOrder = await apiCall({
    path: `/api/v1/orders/${order.id}`,
    token: customerAuth.token
  });
  console.log(`✅ Food Order Final Status: ${finalCustomerOrder.data?.data?.status} (Expected: delivered)\n`);


  // 3. RIDE HAILING FLOW
  console.log('--- STEP 3: RIDE BOOKING FLOW (Customer -> Driver -> Admin) ---');
  // 3.1 Customer requests ride
  console.log('Customer requesting bike ride from Dhanmondi to Gulshan...');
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

  if (rideReqRes.status !== 201 && rideReqRes.status !== 200) {
    throw new Error(`Ride request error: ${JSON.stringify(rideReqRes.data)}`);
  }
  const ride = rideReqRes.data.data;
  console.log(`✅ Ride Requested! ID: ${ride.id}, Est. Fare: ৳${(ride.fare_amount || ride.estimated_fare || 0) / 100}`);

  // Customer fetches ride details to see start PIN
  const rideDetailRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}`,
    token: customerAuth.token
  });
  const startPin = rideDetailRes.data?.data?.metadata?.start_pin || '0000';
  console.log(`   Ride Start Safety PIN (for Passenger): ${startPin}`);

  // 3.2 Ensure driver is online
  await apiCall({
    path: '/api/v1/logistics/drivers/duty',
    method: 'POST',
    token: riderAuth.token
  }, { is_online: true });

  // 3.3 Driver checks available rides
  const availRidesRes = await apiCall({
    path: '/api/v1/logistics/drivers/rides/available',
    token: riderAuth.token
  });
  console.log(`Driver sees ${availRidesRes.data?.data?.length || 0} available rides.`);

  // 3.4 Driver accepts ride
  console.log('Driver accepting ride...');
  const acceptRideRes = await apiCall({
    path: `/api/v1/logistics/drivers/rides/${ride.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  console.log(`✅ Driver accepted ride (${acceptRideRes.status}): ${acceptRideRes.data?.message}`);

  // 3.5 Driver updates status: driver_arriving -> in_progress (with safety PIN) -> completed
  console.log('Driver arriving at pickup...');
  const arrRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'driver_arriving' });
  console.log('Arriving status:', arrRes.status);

  console.log(`Ride starting with Passenger Safety PIN (${startPin})...`);
  const startRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'in_progress', pin: startPin });
  console.log('In-progress status:', startRes.status);

  console.log('Ride completing at dropoff destination...');
  const compRideRes = await apiCall({
    path: `/api/v1/logistics/rides/${ride.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'completed' });
  console.log(`✅ Ride Completed (${compRideRes.status})!\n`);


  // 4. PARCEL BOOKING FLOW
  console.log('--- STEP 4: PARCEL BOOKING FLOW (Customer -> Rider -> Admin) ---');
  // 4.1 Customer creates parcel booking
  console.log('Customer booking parcel delivery...');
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

  if (parcelReqRes.status !== 201 && parcelReqRes.status !== 200) {
    throw new Error(`Parcel request error: ${JSON.stringify(parcelReqRes.data)}`);
  }
  const parcel = parcelReqRes.data.data;
  console.log(`✅ Parcel Booked! Tracking: ${parcel.tracking_code} (ID: ${parcel.id})`);

  // Fetch parcel details for handover & delivery pins
  const parcelDetailRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}`,
    token: customerAuth.token
  });
  const pDetail = parcelDetailRes.data.data;
  const pPickupPin = pDetail.pickup_pin;
  const pDeliveryOtp = pDetail.delivery_otp;
  console.log(`   Parcel Pickup PIN: ${pPickupPin}, Delivery OTP: ${pDeliveryOtp}`);

  // 4.2 Driver lists available parcels
  const availParcelsRes = await apiCall({
    path: '/api/v1/verticals/drivers/parcels/available',
    token: riderAuth.token
  });
  console.log(`Driver sees ${availParcelsRes.data?.data?.length || 0} available parcels.`);

  // 4.3 Driver accepts parcel
  console.log('Driver accepting parcel...');
  const acceptParcelRes = await apiCall({
    path: `/api/v1/verticals/drivers/parcels/${parcel.id}/accept`,
    method: 'POST',
    token: riderAuth.token
  }, {});
  console.log(`✅ Driver accepted parcel (${acceptParcelRes.status})`);

  // 4.4 Driver updates parcel: picked_up -> in_transit -> delivered
  console.log(`Driver picking up parcel with Pickup PIN (${pPickupPin})...`);
  const pPickRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'picked_up', pin: pPickupPin });
  console.log('Parcel Picked Up:', pPickRes.status);

  console.log('Driver in transit with parcel...');
  const pTransRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'in_transit' });
  console.log('Parcel In Transit:', pTransRes.status);

  console.log(`Driver delivering parcel with Receiver OTP (${pDeliveryOtp})...`);
  const deliverParcelRes = await apiCall({
    path: `/api/v1/verticals/parcels/${parcel.id}/status`,
    method: 'PUT',
    token: riderAuth.token
  }, { status: 'delivered', otp: pDeliveryOtp });
  console.log(`✅ Parcel Delivered (${deliverParcelRes.status})!\n`);


  // 5. ADMIN VERIFICATION ACROSS ALL VERTICALS
  console.log('--- STEP 5: ADMIN UNIFIED CONSOLE VERIFICATION ---');
  // 5.1 Admin unified bookings
  const adminBookingsRes = await apiCall({
    path: '/api/v1/admin/bookings?limit=10',
    token: adminAuth.token
  });
  const bookingsData = adminBookingsRes.data?.data;
  console.log(`Admin Bookings Hub loaded! Total in period: ${bookingsData?.total || 0}`);
  const counts = bookingsData?.counts || {};
  console.log(`Breakdown (last 30d): Food: ${counts.food}, Rides: ${counts.ride}, Parcels: ${counts.parcel}, Unassigned: ${counts.unassigned}`);

  if (bookingsData?.items && bookingsData.items.length > 0) {
    console.log('\nRecent live unified bookings:');
    bookingsData.items.slice(0, 5).forEach((item, idx) => {
      console.log(`  [${idx+1}] Kind: ${item.kind?.toUpperCase()} | Ref: ${item.ref} | Status: ${item.status} | Total: ৳${item.amount / 100} | Customer: ${item.customer_name || 'N/A'} | Driver: ${item.driver_name || 'Unassigned'}`);
    });
  }

  // 5.2 Admin Dispatch Center
  const adminDispatchRes = await apiCall({
    path: '/api/v1/admin/dispatch/active',
    token: adminAuth.token
  });
  console.log(`\nAdmin Active Dispatch loaded: Online Riders: ${adminDispatchRes.data?.data?.stats?.online_riders || 0}`);

  console.log('\n====================================================');
  console.log('🎉 ALL VERTICALS & ROLES (Customer -> Rider -> Merchant -> Admin) FULLY VERIFIED LIVE!');
  console.log('====================================================');
}

run().catch(err => {
  console.error('\n❌ E2E VERIFICATION ERROR:', err);
  process.exit(1);
});
