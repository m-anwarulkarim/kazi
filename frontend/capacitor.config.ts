import type { CapacitorConfig } from '@capacitor/cli';

const isRider = process.env.KAZI_APP === 'rider';
const BASE_URL = 'https://kazi.areabazar.com';

const config: CapacitorConfig = {
  appId: isRider ? 'com.kazi.rider' : 'com.kazi.superapp',
  appName: isRider ? 'KAZI Rider' : 'KAZI SuperApp',
  webDir: 'build/client',
  server: {
    url: isRider ? `${BASE_URL}/rider` : BASE_URL,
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
