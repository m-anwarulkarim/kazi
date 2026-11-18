import type { CapacitorConfig } from '@capacitor/cli';

const config: CapacitorConfig = {
  appId: 'com.kazi.superapp',
  appName: 'KAZI SuperApp',
  webDir: 'build/client',
  server: {
    // Android Emulator host loopback: 10.0.2.2:3000
    // Physical device on your WiFi: 192.168.0.103:3000
    // Production domain: https://yourdomain.com
    url: 'http://10.0.2.2:3000',
    cleartext: true,
    androidScheme: 'https'
  },
  android: {
    allowMixedContent: true
  }
};

export default config;
