package com.kazi.superapp;

import android.app.NotificationManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import java.net.HttpURLConnection;
import java.net.URL;

public class CallActionReceiver extends BroadcastReceiver {
    public static final String ACTION_DECLINE_CALL = "com.kazi.superapp.ACTION_DECLINE_CALL";
    public static final String ACTION_CALL_CANCELLED = "com.kazi.superapp.ACTION_CALL_CANCELLED";
    public static final int CALL_NOTIFICATION_ID = 78801;

    @Override
    public void onReceive(Context context, Intent intent) {
        if (intent == null) return;
        String action = intent.getAction();
        String callId = intent.getStringExtra("call_id");

        if (ACTION_DECLINE_CALL.equals(action)) {
            CallRingtoneController.stop();
            NotificationManager nm = (NotificationManager) context.getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm != null) {
                nm.cancel(CALL_NOTIFICATION_ID);
            }
            Intent closeUi = new Intent(ACTION_CALL_CANCELLED);
            closeUi.setPackage(context.getPackageName());
            closeUi.putExtra("call_id", callId);
            context.sendBroadcast(closeUi);

            if (callId != null && !callId.isEmpty()) {
                postEndCallAsync(callId);
            }
        }
    }

    public static void postEndCallAsync(final String callId) {
        new Thread(() -> {
            HttpURLConnection conn = null;
            try {
                URL url = new URL("https://kaziai.tech/api/v1/calls/" + callId + "/end");
                conn = (HttpURLConnection) url.openConnection();
                conn.setRequestMethod("POST");
                conn.setConnectTimeout(5000);
                conn.setReadTimeout(5000);
                conn.setRequestProperty("Content-Type", "application/json");
                conn.setDoOutput(true);
                conn.getOutputStream().write("{}".getBytes("UTF-8"));
                conn.getResponseCode();
            } catch (Exception ignored) {
            } finally {
                if (conn != null) {
                    conn.disconnect();
                }
            }
        }).start();
    }
}
