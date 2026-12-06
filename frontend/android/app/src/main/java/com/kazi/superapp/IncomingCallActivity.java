package com.kazi.superapp;

import android.app.KeyguardManager;
import android.app.NotificationManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;
import androidx.appcompat.app.AppCompatActivity;

public class IncomingCallActivity extends AppCompatActivity {
    private String callId = "";
    private String acceptUrl = "";
    private final Handler timeoutHandler = new Handler(Looper.getMainLooper());
    private final Runnable autoDismissRunnable = this::finishCallScreen;

    private final BroadcastReceiver cancelReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            String cancelledId = intent != null ? intent.getStringExtra("call_id") : null;
            if (cancelledId == null || cancelledId.isEmpty() || cancelledId.equals(callId)) {
                finishCallScreen();
            }
        }
    };

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        configureLockScreenWindow();

        IntentFilter filter = new IntentFilter(CallActionReceiver.ACTION_CALL_CANCELLED);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(cancelReceiver, filter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            registerReceiver(cancelReceiver, filter);
        }

        bindFromIntent(getIntent());
        timeoutHandler.postDelayed(autoDismissRunnable, 65000);
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        bindFromIntent(intent);
    }

    private void configureLockScreenWindow() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O_MR1) {
            setShowWhenLocked(true);
            setTurnScreenOn(true);
            KeyguardManager km = (KeyguardManager) getSystemService(Context.KEYGUARD_SERVICE);
            if (km != null) {
                km.requestDismissKeyguard(this, null);
            }
        } else {
            getWindow().addFlags(
                WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED
                    | WindowManager.LayoutParams.FLAG_TURN_SCREEN_ON
                    | WindowManager.LayoutParams.FLAG_DISMISS_KEYGUARD
            );
        }
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    }

    private int dp(int v) {
        return (int) TypedValue.applyDimension(
            TypedValue.COMPLEX_UNIT_DIP,
            v,
            getResources().getDisplayMetrics()
        );
    }

    private void bindFromIntent(Intent intent) {
        callId = intent != null && intent.getStringExtra("call_id") != null ? intent.getStringExtra("call_id") : "";
        String callerName = intent != null && intent.getStringExtra("caller_name") != null
            ? intent.getStringExtra("caller_name")
            : "KAZI Live Call";
        String callerPhone = intent != null && intent.getStringExtra("caller_phone") != null
            ? intent.getStringExtra("caller_phone")
            : "";
        String topic = intent != null && intent.getStringExtra("topic") != null
            ? intent.getStringExtra("topic")
            : "HD In-App Audio Call";
        String orderRef = intent != null && intent.getStringExtra("order_ref") != null
            ? intent.getStringExtra("order_ref")
            : "";
        acceptUrl = intent != null && intent.getStringExtra("accept_url") != null
            ? intent.getStringExtra("accept_url")
            : "https://kaziai.tech/?accept_call=" + callId;

        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setGravity(Gravity.CENTER_HORIZONTAL);
        root.setBackgroundColor(Color.parseColor("#04110D"));
        root.setPadding(dp(28), dp(64), dp(28), dp(52));

        // Top Live Badge
        TextView badge = new TextView(this);
        badge.setText("● KAZI LIVE AUDIO CALL");
        badge.setTextColor(Color.parseColor("#00EB79"));
        badge.setTextSize(TypedValue.COMPLEX_UNIT_SP, 12);
        badge.setTypeface(Typeface.DEFAULT_BOLD);
        badge.setPadding(dp(14), dp(6), dp(14), dp(6));
        GradientDrawable badgeBg = new GradientDrawable();
        badgeBg.setCornerRadius(dp(20));
        badgeBg.setColor(Color.parseColor("#1400EB79"));
        badgeBg.setStroke(dp(1), Color.parseColor("#5500EB79"));
        badge.setBackground(badgeBg);
        root.addView(badge);

        // Avatar Circle
        View spacerTop = new View(this);
        root.addView(spacerTop, new LinearLayout.LayoutParams(1, dp(42)));

        TextView avatar = new TextView(this);
        String initials = callerName.trim().length() >= 2
            ? callerName.trim().substring(0, 2).toUpperCase()
            : "KZ";
        avatar.setText(initials);
        avatar.setGravity(Gravity.CENTER);
        avatar.setTextColor(Color.parseColor("#04110D"));
        avatar.setTextSize(TypedValue.COMPLEX_UNIT_SP, 34);
        avatar.setTypeface(Typeface.DEFAULT_BOLD);
        GradientDrawable avatarBg = new GradientDrawable();
        avatarBg.setShape(GradientDrawable.OVAL);
        avatarBg.setColor(Color.parseColor("#00EB79"));
        avatar.setBackground(avatarBg);
        root.addView(avatar, new LinearLayout.LayoutParams(dp(104), dp(104)));

        // Caller Name
        TextView nameTv = new TextView(this);
        nameTv.setText(callerName);
        nameTv.setGravity(Gravity.CENTER);
        nameTv.setTextColor(Color.WHITE);
        nameTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 26);
        nameTv.setTypeface(Typeface.DEFAULT_BOLD);
        LinearLayout.LayoutParams nameLp = new LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        );
        nameLp.topMargin = dp(24);
        root.addView(nameTv, nameLp);

        // Masked Phone / Subtitle
        TextView subTv = new TextView(this);
        String subText = !callerPhone.isEmpty() ? callerPhone + " · " + topic : topic;
        subTv.setText(subText);
        subTv.setGravity(Gravity.CENTER);
        subTv.setTextColor(Color.parseColor("#A7F3D0"));
        subTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 14);
        LinearLayout.LayoutParams subLp = new LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        );
        subLp.topMargin = dp(8);
        root.addView(subTv, subLp);

        // Order Context Pill (if attached)
        if (!orderRef.isEmpty()) {
            TextView orderTv = new TextView(this);
            orderTv.setText("Order #" + orderRef);
            orderTv.setTextColor(Color.parseColor("#FDE68A"));
            orderTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 13);
            orderTv.setTypeface(Typeface.MONOSPACE, Typeface.BOLD);
            orderTv.setPadding(dp(14), dp(6), dp(14), dp(6));
            GradientDrawable orderBg = new GradientDrawable();
            orderBg.setCornerRadius(dp(12));
            orderBg.setColor(Color.parseColor("#26F59E0B"));
            orderTv.setBackground(orderBg);
            LinearLayout.LayoutParams ordLp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.WRAP_CONTENT,
                LinearLayout.LayoutParams.WRAP_CONTENT
            );
            ordLp.topMargin = dp(14);
            root.addView(orderTv, ordLp);
        }

        // Flexible Middle Spacer
        View flex = new View(this);
        root.addView(flex, new LinearLayout.LayoutParams(1, 0, 1f));

        // Bottom Action Buttons Row (Decline | Accept)
        LinearLayout actions = new LinearLayout(this);
        actions.setOrientation(LinearLayout.HORIZONTAL);
        actions.setGravity(Gravity.CENTER);

        Button declineBtn = new Button(this);
        declineBtn.setText("✕  ক্যানসেল / Decline");
        declineBtn.setAllCaps(false);
        declineBtn.setTextColor(Color.WHITE);
        declineBtn.setTextSize(TypedValue.COMPLEX_UNIT_SP, 15);
        declineBtn.setTypeface(Typeface.DEFAULT_BOLD);
        GradientDrawable decBg = new GradientDrawable();
        decBg.setCornerRadius(dp(28));
        decBg.setColor(Color.parseColor("#E11D48"));
        declineBtn.setBackground(decBg);
        declineBtn.setOnClickListener(v -> onDeclineClicked());

        Button acceptBtn = new Button(this);
        acceptBtn.setText("📞  রিসিভ / Accept");
        acceptBtn.setAllCaps(false);
        acceptBtn.setTextColor(Color.parseColor("#04110D"));
        acceptBtn.setTextSize(TypedValue.COMPLEX_UNIT_SP, 15);
        acceptBtn.setTypeface(Typeface.DEFAULT_BOLD);
        GradientDrawable accBg = new GradientDrawable();
        accBg.setCornerRadius(dp(28));
        accBg.setColor(Color.parseColor("#00EB79"));
        acceptBtn.setBackground(accBg);
        acceptBtn.setOnClickListener(v -> onAcceptClicked());

        LinearLayout.LayoutParams btnLpLeft = new LinearLayout.LayoutParams(0, dp(56), 1f);
        btnLpLeft.rightMargin = dp(10);
        LinearLayout.LayoutParams btnLpRight = new LinearLayout.LayoutParams(0, dp(56), 1f);
        btnLpRight.leftMargin = dp(10);

        actions.addView(declineBtn, btnLpLeft);
        actions.addView(acceptBtn, btnLpRight);
        root.addView(actions, new LinearLayout.LayoutParams(
            LinearLayout.LayoutParams.MATCH_PARENT,
            LinearLayout.LayoutParams.WRAP_CONTENT
        ));

        setContentView(root);
    }

    private void onAcceptClicked() {
        CallRingtoneController.stop();
        cancelCallNotification();

        Intent main = new Intent(this, MainActivity.class);
        main.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        main.putExtra(MainActivity.EXTRA_ACCEPT_CALL_URL, acceptUrl);
        startActivity(main);
        finish();
    }

    private void onDeclineClicked() {
        CallRingtoneController.stop();
        cancelCallNotification();
        if (callId != null && !callId.isEmpty()) {
            CallActionReceiver.postEndCallAsync(callId);
        }
        finish();
    }

    private void cancelCallNotification() {
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) {
            nm.cancel(CallActionReceiver.CALL_NOTIFICATION_ID);
        }
    }

    private void finishCallScreen() {
        CallRingtoneController.stop();
        cancelCallNotification();
        if (!isFinishing()) {
            finish();
        }
    }

    @Override
    protected void onDestroy() {
        timeoutHandler.removeCallbacks(autoDismissRunnable);
        try {
            unregisterReceiver(cancelReceiver);
        } catch (Exception ignored) {
        }
        super.onDestroy();
    }
}
