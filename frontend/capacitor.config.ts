import type { CapacitorConfig } from '@capacitor/cli';

const appMode = process.env.KAZI_APP;
const isRider = appMode === 'rider';
const isMerchant = appMode === 'merchant';
const isAdmin = appMode === 'admin';
const BASE_URL = 'https://kaziai.tech';

const config: CapacitorConfig = {
  appId: isRider
    ? 'com.kazi.rider'
    : isMerchant
      ? 'com.kazi.merchant'
      : isAdmin
        ? 'com.kazi.admin'
        : 'com.kazi.superapp',
  appName: isRider
    ? 'KAZI Rider'
    : isMerchant
      ? 'KAZI Merchant'
      : isAdmin
        ? 'KAZI Admin'
        : 'KAZI SuperApp',
  webDir: 'build/client',
  server: {
    url: isRider
      ? `${BASE_URL}/rider`
      : isMerchant
        ? `${BASE_URL}/merchant`
        : isAdmin
          ? `${BASE_URL}/admin`
          : BASE_URL,
    cleartext: false,
    androidScheme: 'https'
  },
  android: {
    allowMixedContent: false,
    // Required by @capacitor-community/background-geolocation: without the
    // legacy bridge, Android silently stops delivering location updates to
    // the WebView after ~5 minutes in the background.
    // https://github.com/capacitor-community/background-geolocation/issues/89
    useLegacyBridge: true
  },
  plugins: {
    PushNotifications: {
      presentationOptions: ['badge', 'sound', 'alert']
    }
  }
};

export default config;
