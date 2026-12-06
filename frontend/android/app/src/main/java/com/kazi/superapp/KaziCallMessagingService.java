package com.kazi.superapp;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.os.Build;
import androidx.annotation.NonNull;
import androidx.core.app.NotificationCompat;
import com.capacitorjs.plugins.pushnotifications.MessagingService;
import com.google.firebase.messaging.RemoteMessage;
import java.util.Map;

public class KaziCallMessagingService extends MessagingService {
    private static final String CALL_CHANNEL_ID = "kazi_incoming_calls_v1";

    @Override
    public void onMessageReceived(@NonNull RemoteMessage remoteMessage) {
        Map<String, String> data = remoteMessage.getData();
        String type = data != null ? data.get("type") : null;

        if ("INCOMING_CALL".equals(type)) {
            handleIncomingCallPush(data);
            return;
        }
        if ("CALL_CANCELLED".equals(type)) {
            handleCallCancelledPush(data);
            return;
        }

        super.onMessageReceived(remoteMessage);
    }

    private void handleIncomingCallPush(Map<String, String> data) {
        String callId = safe(data.get("call_id"));
        if (callId.isEmpty()) return;

        String callerName = safeOr(data.get("caller_name"), "KAZI Live Call");
        String callerPhone = safe(data.get("caller_phone"));
        String topic = safeOr(data.get("topic"), "HD In-App Audio Call");
        String orderRef = safe(data.get("order_ref"));
        String linkPath = safeOr(data.get("link_url"), "/?accept_call=" + callId);
        String acceptUrl = linkPath.startsWith("http")
            ? linkPath
            : "https://kaziai.tech" + (linkPath.startsWith("/") ? linkPath : "/" + linkPath);

        ensureCallChannel();
        CallRingtoneController.start(this);

        // Full-Screen Lock-Screen Activity Intent
        Intent fullScreenIntent = new Intent(this, IncomingCallActivity.class);
        fullScreenIntent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        fullScreenIntent.putExtra("call_id", callId);
        fullScreenIntent.putExtra("caller_name", callerName);
        fullScreenIntent.putExtra("caller_phone", callerPhone);
        fullScreenIntent.putExtra("topic", topic);
        fullScreenIntent.putExtra("order_ref", orderRef);
        fullScreenIntent.putExtra("accept_url", acceptUrl);

        int piFlags = PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE;
        PendingIntent fullScreenPi = PendingIntent.getActivity(this, 78810, fullScreenIntent, piFlags);

        // Direct Accept Action -> Opens MainActivity with deep link
        Intent acceptIntent = new Intent(this, MainActivity.class);
        acceptIntent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        acceptIntent.putExtra(MainActivity.EXTRA_ACCEPT_CALL_URL, acceptUrl);
        PendingIntent acceptPi = PendingIntent.getActivity(this, 78811, acceptIntent, piFlags);

        // Direct Decline Action -> Background HTTP POST /calls/{id}/end
        Intent declineIntent = new Intent(this, CallActionReceiver.class);
        declineIntent.setAction(CallActionReceiver.ACTION_DECLINE_CALL);
        declineIntent.putExtra("call_id", callId);
        PendingIntent declinePi = PendingIntent.getBroadcast(this, 78812, declineIntent, piFlags);

        String contentText = !callerPhone.isEmpty() ? callerPhone + " · " + topic : topic;
        if (!orderRef.isEmpty()) {
            contentText = "#" + orderRef + " · " + contentText;
        }

        NotificationCompat.Builder builder = new NotificationCompat.Builder(this, CALL_CHANNEL_ID)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle("📞 Incoming Call: " + callerName)
            .setContentText(contentText)
            .setPriority(NotificationCompat.PRIORITY_MAX)
            .setCategory(NotificationCompat.CATEGORY_CALL)
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
            .setOngoing(true)
            .setAutoCancel(true)
            .setTimeoutAfter(65000)
            .setContentIntent(fullScreenPi)
            .setFullScreenIntent(fullScreenPi, true)
            .addAction(0, "Accept / রিসিভ", acceptPi)
            .addAction(0, "Decline / ক্যানসেল", declinePi);

        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) {
            nm.notify(CallActionReceiver.CALL_NOTIFICATION_ID, builder.build());
        }
    }

    private void handleCallCancelledPush(Map<String, String> data) {
        String callId = data != null ? safe(data.get("call_id")) : "";
        CallRingtoneController.stop();
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) {
            nm.cancel(CallActionReceiver.CALL_NOTIFICATION_ID);
        }
        Intent cancelBroadcast = new Intent(CallActionReceiver.ACTION_CALL_CANCELLED);
        cancelBroadcast.setPackage(getPackageName());
        cancelBroadcast.putExtra("call_id", callId);
        sendBroadcast(cancelBroadcast);
    }

    private void ensureCallChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm == null) return;
            NotificationChannel existing = nm.getNotificationChannel(CALL_CHANNEL_ID);
            if (existing != null) return;

            NotificationChannel channel = new NotificationChannel(
                CALL_CHANNEL_ID,
                "Incoming Live Calls",
                NotificationManager.IMPORTANCE_HIGH
            );
            channel.setDescription("Full-screen alerts for incoming KAZI HD audio calls");
            channel.setLockscreenVisibility(Notification.VISIBILITY_PUBLIC);
            // Sound & vibration are managed cleanly by CallRingtoneController so Cancel stops them in 0ms
            channel.setSound(null, null);
            channel.enableVibration(false);
            nm.createNotificationChannel(channel);
        }
    }

    private static String safe(String v) {
        return v == null ? "" : v.trim();
    }

    private static String safeOr(String v, String fallback) {
        String s = safe(v);
        return s.isEmpty() ? fallback : s;
    }
}
