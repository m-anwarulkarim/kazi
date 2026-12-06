package com.kazi.superapp;

import android.content.Context;
import android.media.AudioAttributes;
import android.media.Ringtone;
import android.media.RingtoneManager;
import android.net.Uri;
import android.os.Build;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.os.VibratorManager;

public final class CallRingtoneController {
    private static Ringtone currentRingtone;
    private static Vibrator currentVibrator;

    private CallRingtoneController() {}

    public static synchronized void start(Context context) {
        stop();
        try {
            Context appCtx = context.getApplicationContext();
            Uri uri = RingtoneManager.getDefaultUri(RingtoneManager.TYPE_RINGTONE);
            if (uri == null) {
                uri = RingtoneManager.getDefaultUri(RingtoneManager.TYPE_NOTIFICATION);
            }
            Ringtone r = RingtoneManager.getRingtone(appCtx, uri);
            if (r != null) {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.LOLLIPOP) {
                    r.setAudioAttributes(new AudioAttributes.Builder()
                        .setUsage(AudioAttributes.USAGE_NOTIFICATION_RINGTONE)
                        .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
                        .build());
                }
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
                    r.setLooping(true);
                }
                r.play();
                currentRingtone = r;
            }

            Vibrator vib;
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                VibratorManager vm = (VibratorManager) appCtx.getSystemService(Context.VIBRATOR_MANAGER_SERVICE);
                vib = vm != null ? vm.getDefaultVibrator() : null;
            } else {
                vib = (Vibrator) appCtx.getSystemService(Context.VIBRATOR_SERVICE);
            }
            if (vib != null && vib.hasVibrator()) {
                long[] pattern = new long[]{0, 900, 700};
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                    vib.vibrate(VibrationEffect.createWaveform(pattern, 0));
                } else {
                    vib.vibrate(pattern, 0);
                }
                currentVibrator = vib;
            }
        } catch (Exception ignored) {
        }
    }

    public static synchronized void stop() {
        try {
            if (currentRingtone != null) {
                if (currentRingtone.isPlaying()) {
                    currentRingtone.stop();
                }
                currentRingtone = null;
            }
        } catch (Exception ignored) {
        }
        try {
            if (currentVibrator != null) {
                currentVibrator.cancel();
                currentVibrator = null;
            }
        } catch (Exception ignored) {
        }
    }
}
