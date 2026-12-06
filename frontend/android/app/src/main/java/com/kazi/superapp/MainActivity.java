package com.kazi.superapp;

import android.app.NotificationManager;
import android.content.Context;
import android.content.Intent;
import android.os.Bundle;
import android.webkit.WebView;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {
    public static final String EXTRA_ACCEPT_CALL_URL = "extra_accept_call_url";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        handleAcceptCallIntent(getIntent());
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        handleAcceptCallIntent(intent);
    }

    private void handleAcceptCallIntent(Intent intent) {
        if (intent == null) return;
        final String targetUrl = intent.getStringExtra(EXTRA_ACCEPT_CALL_URL);
        if (targetUrl == null || targetUrl.trim().isEmpty()) return;

        intent.removeExtra(EXTRA_ACCEPT_CALL_URL);
        CallRingtoneController.stop();
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) {
            nm.cancel(CallActionReceiver.CALL_NOTIFICATION_ID);
        }

        if (getBridge() != null && getBridge().getWebView() != null) {
            final WebView webView = getBridge().getWebView();
            webView.postDelayed(() -> webView.loadUrl(targetUrl), 250);
        }
    }
}
