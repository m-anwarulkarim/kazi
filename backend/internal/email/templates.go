package email

import (
	"fmt"
	"html"
	"strings"
	"time"
)

func wrapEmailLayout(title, body string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="bn">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
</head>
<body style="margin:0;padding:0;background-color:#F8F9FD;font-family:'Segoe UI',Arial,sans-serif;color:#1E293B;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#F8F9FD;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:580px;background-color:#FFFFFF;border-radius:20px;overflow:hidden;border:1px solid #E2E8F0;box-shadow:0 4px 24px rgba(15,23,42,0.06);">
          <tr>
            <td style="background:linear-gradient(135deg,#5B4DFF 0%%,#4338CA 100%%);padding:28px 32px;text-align:center;">
              <h1 style="margin:0;color:#FFFFFF;font-size:22px;font-weight:800;letter-spacing:-0.3px;">KAZI SUPERAPP</h1>
              <p style="margin:6px 0 0;color:#E0E7FF;font-size:12px;">Food, Turbo Mart & Express Delivery</p>
            </td>
          </tr>
          <tr>
            <td style="padding:32px;">
              %s
            </td>
          </tr>
          <tr>
            <td style="background-color:#F8FAFC;padding:20px 32px;border-top:1px solid #E2E8F0;text-align:center;">
              <p style="margin:0;font-size:11px;color:#64748B;">© %d KAZI SuperApp. This email was sent automatically.</p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, html.EscapeString(title), body, time.Now().Year())
}

func RenderTestEmail(host string, port int, encryption string) string {
	body := fmt.Sprintf(`
		<div style="text-align:center;margin-bottom:20px;">
			<div style="display:inline-block;padding:8px 16px;background-color:#ECFDF5;color:#059669;border-radius:999px;font-size:12px;font-weight:700;border:1px solid #A7F3D0;">
				SMTP connection successful ✓
			</div>
		</div>
		<h2 style="margin:0 0 12px;font-size:18px;color:#0F172A;">Your SMTP configuration is working correctly!</h2>
		<p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#475569;">
			This test email confirms that the KAZI SuperApp backend can send email through your SMTP server.
		</p>
		<table width="100%%" cellspacing="0" cellpadding="8" style="background-color:#F8FAFC;border-radius:12px;border:1px solid #E2E8F0;font-size:13px;">
			<tr><td style="color:#64748B;">SMTP Host</td><td style="font-weight:700;text-align:right;">%s</td></tr>
			<tr><td style="color:#64748B;">Port</td><td style="font-weight:700;text-align:right;">%d</td></tr>
			<tr><td style="color:#64748B;">Encryption</td><td style="font-weight:700;text-align:right;text-transform:uppercase;">%s</td></tr>
			<tr><td style="color:#64748B;">Timestamp</td><td style="font-weight:700;text-align:right;">%s</td></tr>
		</table>
	`, html.EscapeString(host), port, html.EscapeString(encryption), time.Now().Format("02 Jan 2006, 03:04 PM"))
	return wrapEmailLayout("SMTP Test Email", body)
}

func RenderWelcomeEmail(fullName string) string {
	name := html.EscapeString(fullName)
	if name == "" {
		name = "Valued customer"
	}
	body := fmt.Sprintf(`
		<h2 style="margin:0 0 12px;font-size:20px;color:#0F172A;">Welcome, %s! 🎉</h2>
		<p style="margin:0 0 16px;font-size:14px;line-height:1.7;color:#475569;">
			Your KAZI SuperApp account has been created successfully. You can now order food from the best restaurants and daily essentials from Turbo Mart in minutes.
		</p>
		<div style="background-color:#F5F3FF;border:1px solid #DDD6FE;border-radius:14px;padding:16px;margin:20px 0;">
			<p style="margin:0;font-size:13px;color:#4C1D95;font-weight:600;">
				✓ Super-fast 25–35 minute delivery<br/>
				✓ 100%% Halal-verified restaurants<br/>
				✓ Live GPS order tracking
			</p>
		</div>
	`, name)
	return wrapEmailLayout("Welcome to KAZI SuperApp", body)
}

func RenderOrderConfirmationEmail(data OrderEmailData) string {
	name := html.EscapeString(data.CustomerName)
	if name == "" {
		name = "Valued customer"
	}
	var rows strings.Builder
	for _, item := range data.Items {
		rows.WriteString(fmt.Sprintf(`
			<tr>
				<td style="padding:8px 0;border-bottom:1px solid #F1F5F9;font-size:13px;color:#0F172A;">%s × %d</td>
				<td style="padding:8px 0;border-bottom:1px solid #F1F5F9;font-size:13px;font-weight:700;text-align:right;color:#0F172A;">%.0f</td>
			</tr>
		`, html.EscapeString(item.Name), item.Quantity, item.Price))
	}

	body := fmt.Sprintf(`
		<div style="margin-bottom:16px;">
			<span style="display:inline-block;padding:6px 12px;background-color:#EEF2FF;color:#4F46E5;border-radius:999px;font-size:12px;font-weight:700;">
				Order #%s confirmed
			</span>
		</div>
		<h2 style="margin:0 0 10px;font-size:18px;color:#0F172A;">Thank you, %s!</h2>
		<p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#475569;">
			Your order has been sent to <strong>%s</strong>. The food will be prepared and delivered to your address shortly.
		</p>
		<table width="100%%" cellspacing="0" cellpadding="0" style="margin-bottom:16px;">
			%s
		</table>
		<table width="100%%" cellspacing="0" cellpadding="6" style="background-color:#F8FAFC;border-radius:12px;border:1px solid #E2E8F0;font-size:13px;">
			<tr><td style="color:#64748B;">Subtotal</td><td style="text-align:right;font-weight:600;">%.0f</td></tr>
			<tr><td style="color:#64748B;">Delivery charge</td><td style="text-align:right;font-weight:600;">%.0f</td></tr>
			<tr><td style="color:#64748B;">Discount</td><td style="text-align:right;font-weight:600;color:#059669;">-%.0f</td></tr>
			<tr><td style="border-top:1px solid #CBD5E1;padding-top:10px;font-weight:800;font-size:15px;color:#0F172A;">Total</td><td style="border-top:1px solid #CBD5E1;padding-top:10px;text-align:right;font-weight:800;font-size:15px;color:#5B4DFF;">%.0f</td></tr>
		</table>
		<p style="margin:18px 0 0;font-size:12px;color:#64748B;">
			<strong>Delivery address:</strong> %s<br/>
			<strong>Payment method:</strong> %s
		</p>
	`,
		html.EscapeString(data.OrderNumber),
		name,
		html.EscapeString(data.MerchantName),
		rows.String(),
		data.SubtotalTaka,
		data.DeliveryFeeTaka,
		data.DiscountTaka,
		data.TotalTaka,
		html.EscapeString(data.DeliveryAddress),
		html.EscapeString(strings.ToUpper(data.PaymentMethod)),
	)
	return wrapEmailLayout("Order Confirmation", body)
}

func RenderOTPEmail(code string) string {
	body := fmt.Sprintf(`
		<h2 style="margin:0 0 12px;font-size:18px;color:#0F172A;">Your verification code (OTP)</h2>
		<p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#475569;">
			Use the 6-digit code below to verify your account. For security, do not share this code with anyone.
		</p>
		<div style="text-align:center;margin:24px 0;">
			<div style="display:inline-block;padding:16px 32px;background-color:#EEF2FF;border:2px dashed #5B4DFF;border-radius:14px;font-size:28px;font-weight:900;letter-spacing:8px;color:#4338CA;">
				%s
			</div>
		</div>
		<p style="margin:0;font-size:12px;color:#64748B;">This code expires in 5 minutes. If you did not request it, please ignore this email.</p>
	`, html.EscapeString(code))
	return wrapEmailLayout("Verification OTP", body)
}
