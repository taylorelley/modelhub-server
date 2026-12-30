{{/* title section */}}
Your invoice is ready
---
{{/* content section */}}
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
</head>
<body style="margin:0;padding:0;background-color:#F2F4F7;font-family:'Helvetica Neue',Helvetica,Arial,sans-serif;">
    <div style="background-color:#F2F4F7;padding:32px 12px;">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:600px;margin:0 auto;">
            <tr>
                <td style="background-color:#FFFFFF;border-radius:12px;overflow:hidden;border:1px solid #EAECF0;box-shadow:0px 1px 2px 0px rgba(16,24,40,0.05);">

                    <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
                        <tr>
                            <td style="background:linear-gradient(135deg,#3250BD 0%,#223B99 100%);padding:28px 32px;">
                                <div style="color:#FFFFFF;font-size:18px;font-weight:600;line-height:28px;">Your invoice is ready</div>
                                <div style="color:#ACBDFF;font-size:13px;line-height:20px;margin-top:4px;">Your invoice request has been processed.</div>
                            </td>
                        </tr>
                    </table>

                    <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
                        <tr>
                            <td style="padding:32px;">
                                <p style="margin:0 0 20px;color:#101828;font-size:14px;line-height:22px;">Hello {{.user_name}},</p>
                                <p style="margin:0 0 20px;color:#475467;font-size:14px;line-height:22px;">The invoice you requested has been issued. Its details are below.</p>

                                <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="border:1px solid #EAECF0;border-radius:8px;overflow:hidden;">
                                    <tr>
                                        <td style="padding:12px 16px;background-color:#F9FAFB;color:#667085;font-size:13px;line-height:18px;width:120px;">Billed to</td>
                                        <td style="padding:12px 16px;color:#101828;font-size:14px;line-height:22px;">{{.invoice_title}}</td>
                                    </tr>
                                    {{if .invoice_type}}
                                    <tr>
                                        <td style="padding:12px 16px;background-color:#F9FAFB;color:#667085;font-size:13px;line-height:18px;">Invoice type</td>
                                        <td style="padding:12px 16px;color:#101828;font-size:14px;line-height:22px;">{{if eq .invoice_type "vat"}}VAT invoice{{else if eq .invoice_type "ordinary"}}Standard invoice{{else}}{{.invoice_type}}{{end}}</td>
                                    </tr>
                                    {{end}}
                                    <tr>
                                        <td style="padding:12px 16px;background-color:#F9FAFB;color:#667085;font-size:13px;line-height:18px;">Amount</td>
                                        <td style="padding:12px 16px;color:#3250BD;font-size:14px;line-height:22px;font-weight:600;">${{.amount}}</td>
                                    </tr>
                                    {{if .invoice_date}}
                                    <tr>
                                        <td style="padding:12px 16px;background-color:#F9FAFB;color:#667085;font-size:13px;line-height:18px;">Issue date</td>
                                        <td style="padding:12px 16px;color:#101828;font-size:14px;line-height:22px;">{{.invoice_date}}</td>
                                    </tr>
                                    {{end}}
                                </table>

                                {{if .invoice_url}}
                                <div style="text-align:center;margin:28px 0 12px;">
                                    <a href="{{.invoice_url}}" style="display:inline-block;background-color:#3250BD;color:#FFFFFF;text-decoration:none;font-size:15px;font-weight:600;line-height:20px;padding:12px 48px;border-radius:8px;">Download invoice</a>
                                </div>
                                <p style="text-align:center;margin:0;color:#98A2B3;font-size:12px;line-height:18px;">If the button does not work, copy this link into your browser:<br><span style="word-break:break-all;color:#3250BD;">{{.invoice_url}}</span></p>
                                {{end}}
                            </td>
                        </tr>
                    </table>

                    <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
                        <tr>
                            <td style="padding:20px 32px;border-top:1px solid #EAECF0;color:#667085;font-size:12px;line-height:20px;">
                                This email was sent automatically. Please do not reply. Contact support if you have questions.
                            </td>
                        </tr>
                    </table>

                </td>
            </tr>
        </table>
        <p style="text-align:center;color:#98A2B3;font-size:12px;margin:16px 0 0;">ModelHub</p>
    </div>
</body>
</html>